package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const usbMessagesProvider = "content://" + callerIDPackage + ".messages/access"

type usbMessageEvent struct {
	Sequence  int64  `json:"seq"`
	ID        string `json:"id"`
	Event     string `json:"event"`
	Transport string `json:"transport"`
	Address   string `json:"address,omitempty"`
	Body      string `json:"body,omitempty"`
}

type usbMessageJob struct {
	ID        string `json:"id"`
	To        string `json:"to"`
	Body      string `json:"body"`
	Transport string `json:"transport"`
}

func usbMessageProviderCall(serial, method, argument string, result any) error {
	args := []string{"-s", serial, "shell", "content", "call", "--user", "0", "--uri", usbMessagesProvider, "--method", method}
	if argument != "" {
		args = append(args, "--arg", argument)
	}
	output, ok := run(5*time.Second, "adb", args...)
	if !ok {
		return errors.New("USB message provider unavailable")
	}
	payload := callerIDPayload.FindStringSubmatch(output)
	if len(payload) != 2 {
		return errors.New("invalid USB message provider response")
	}
	data, err := base64.RawURLEncoding.DecodeString(payload[1])
	if err != nil {
		return err
	}
	return json.Unmarshal(data, result)
}

func exchangeUSBMessages(ctx context.Context, verification VerificationState, ready bool, event *usbMessageEvent) (*usbMessageJob, error) {
	api, err := url.Parse(verification.APIBase)
	if err != nil || api.Scheme != "https" || api.Host == "" || api.User != nil || api.RawQuery != "" || api.Fragment != "" {
		return nil, errors.New("invalid USB message API URL")
	}
	body, err := json.Marshal(struct {
		Ready bool             `json:"ready"`
		Event *usbMessageEvent `json:"event,omitempty"`
	}{ready, event})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(verification.APIBase, "/")+"/v1/mobile-gateways/android-usb/messages/sync", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+verification.USBToken)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("USB message sync rejected")
	}
	var payload struct {
		Job *usbMessageJob `json:"job"`
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&payload)
	return payload.Job, err
}

func (s *Server) syncUSBMessages(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.syncUSBMessageOnce(ctx)
		}
	}
}

func (s *Server) syncUSBMessageOnce(ctx context.Context) {
	p := s.cfg.Load()
	v := s.cfg.LoadVerification()
	if !p.usb() || p.DID == "" || p.DID != v.VerifiedNumber || v.USBToken == "" {
		return
	}
	ready := usbCallerIDStatus(p.USBSerial).SMS
	var event usbMessageEvent
	var current *usbMessageEvent
	if ready {
		ready = usbMessageProviderCall(p.USBSerial, "peek", "", &event) == nil
		if ready && event.Sequence > 0 {
			current = &event
		}
	}
	job, err := exchangeUSBMessages(ctx, v, ready, current)
	if err != nil || !ready || s.cfg.Load() != p || s.cfg.LoadVerification() != v {
		return
	}
	if current != nil {
		var ack struct{ OK bool }
		if usbMessageProviderCall(p.USBSerial, "ack", strconv.FormatInt(event.Sequence, 10), &ack) != nil || !ack.OK {
			return
		}
	}
	if job == nil {
		return
	}
	raw, err := json.Marshal(job)
	if err != nil {
		return
	}
	// Android reserves the UUID before invoking SmsManager. The next sync reports the result;
	// a lost ADB response is ambiguous and must never cause a second submission with a new UUID.
	var response struct{ OK bool }
	_ = usbMessageProviderCall(p.USBSerial, "send", base64.RawURLEncoding.EncodeToString(raw), &response)
}
