package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	callerIDPackage  = "com.koreaaitel.gateway.callerid"
	callerIDProvider = "content://" + callerIDPackage + ".bridge/access"
	callerIDAPK      = "/opt/clawops-gw/lib/android-usb/caller-id.apk"
)

var callerIDPayload = regexp.MustCompile(`^(?:Result: )?Bundle\[\{payload=([A-Za-z0-9_-]+)\}\]$`)

type callerIDStatus struct {
	Connected bool `json:"connected"`
	Bundled   bool `json:"bundled"`
	Installed bool `json:"installed"`
	Readable  bool `json:"readable"`
	Phone     bool `json:"phone"`
	CallLog   bool `json:"call_log"`
	SMS       bool `json:"sms"`
}

func decodeCallerIDStatus(output string, status *callerIDStatus) bool {
	match := callerIDPayload.FindStringSubmatch(output)
	if len(match) == 0 {
		return false
	}
	data, err := base64.RawURLEncoding.DecodeString(match[1])
	if err != nil {
		return false
	}
	var permissions struct {
		Phone   *bool `json:"phone"`
		CallLog *bool `json:"call_log"`
		SMS     bool  `json:"sms"`
	}
	if json.Unmarshal(data, &permissions) != nil || permissions.Phone == nil || permissions.CallLog == nil {
		return false
	}
	status.Phone, status.CallLog = *permissions.Phone, *permissions.CallLog
	status.SMS = permissions.SMS
	return true
}

func authorizedUSBPhone(serial string) bool {
	if !usbSerialPattern.MatchString(serial) {
		return false
	}
	out, ok := run(4*time.Second, "adb", "devices", "-l")
	if !ok {
		return false
	}
	for _, phone := range parseUSBPhones(out) {
		if phone.Serial == serial && phone.State == "device" {
			return true
		}
	}
	return false
}

func usbCallerIDStatus(serial string) callerIDStatus {
	info, err := os.Stat(callerIDAPK)
	status := callerIDStatus{Bundled: err == nil && info.Mode().IsRegular(), Connected: authorizedUSBPhone(serial)}
	if !status.Connected {
		return status
	}
	out, ok := run(4*time.Second, "adb", "-s", serial, "shell", "pm", "path", "--user", "0", callerIDPackage)
	status.Installed = ok && strings.HasPrefix(out, "package:")
	if status.Installed {
		out, ok = run(4*time.Second, "adb", "-s", serial, "shell", "content", "call", "--user", "0", "--uri", callerIDProvider, "--method", "status")
		if ok {
			status.Readable = decodeCallerIDStatus(out, &status)
		}
	}
	return status
}

func (s *Server) handleCallerIDStatus(w http.ResponseWriter, r *http.Request) {
	p := s.cfg.Load()
	if !p.usb() || p.USBSerial == "" {
		writeJSON(w, http.StatusOK, callerIDStatus{})
		return
	}
	writeJSON(w, http.StatusOK, usbCallerIDStatus(p.USBSerial))
}

func (s *Server) handleCallerIDSetup(w http.ResponseWriter, r *http.Request) {
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			writeErr(w, http.StatusForbidden, "게이트웨이 설정 화면에서 요청하세요.")
			return
		}
	}
	var body struct {
		Confirm bool `json:"confirm"`
		SMS     bool `json:"sms"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") ||
		decodeJSONBody(r, &body) != nil || !body.Confirm {
		writeErr(w, http.StatusBadRequest, "발신번호 앱 설치와 권한 허용을 선택하세요.")
		return
	}

	s.provisionMu.Lock()
	defer s.provisionMu.Unlock()
	p := s.cfg.Load()
	if !p.usb() {
		writeErr(w, http.StatusConflict, "Android USB 휴대폰을 먼저 선택하세요.")
		return
	}
	status := usbCallerIDStatus(p.USBSerial)
	if !status.Connected || !status.Bundled {
		writeErr(w, http.StatusConflict, "선택한 USB 휴대폰 연결과 게이트웨이 패키지를 확인하세요.")
		return
	}
	// Reinstall with signature verification before granting any permissions, including on retries.
	out, ok := run(60*time.Second, "adb", "-s", p.USBSerial, "install", "--user", "0", "-r", callerIDAPK)
	if !ok || !strings.HasSuffix(out, "Success") {
		writeErr(w, http.StatusConflict, "보조 앱을 설치하지 못했습니다. 갤럭시의 USB 연결과 설치 제한을 확인하세요.")
		return
	}
	// ADB install permits the installer's restricted-permission allowlist. Device policy can still
	// reject a grant, so verify the app's effective permissions instead of trusting CLI exit codes.
	permissions := []string{"android.permission.READ_PHONE_STATE", "android.permission.READ_CALL_LOG"}
	if body.SMS {
		permissions = append(permissions, "android.permission.SEND_SMS", "android.permission.RECEIVE_SMS", "android.permission.READ_SMS")
	}
	for _, permission := range permissions {
		run(8*time.Second, "adb", "-s", p.USBSerial, "shell", "pm", "grant", "--user", "0", callerIDPackage, permission)
	}
	out, ok = run(8*time.Second, "adb", "-s", p.USBSerial, "shell", "am", "start", "--user", "0", "-n", callerIDPackage+"/dev.clawcall.usbsms.ActivateActivity")
	if !ok || strings.Contains(out, "Error") || strings.Contains(out, "Exception") {
		writeErr(w, http.StatusConflict, "보조 앱을 시작하지 못했습니다. 갤럭시 잠금을 풀고 다시 시도하세요.")
		return
	}
	writeJSON(w, http.StatusOK, usbCallerIDStatus(p.USBSerial))
}
