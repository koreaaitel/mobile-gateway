package main

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var usbSerialPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

type USBPhone struct {
	Serial string `json:"serial"`
	State  string `json:"state"`
	Model  string `json:"model,omitempty"`
}

type USBStatus struct {
	Devices   []USBPhone `json:"devices"`
	Available bool       `json:"available"`
	Ready     bool       `json:"ready"`
	Running   bool       `json:"running"`
}

func parseUSBPhones(output string) []USBPhone {
	phones := []USBPhone{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || !usbSerialPattern.MatchString(fields[0]) || strings.HasPrefix(fields[0], "emulator-") {
			continue
		}
		phone := USBPhone{Serial: fields[0], State: fields[1]}
		usb := false
		for _, item := range fields[2:] {
			usb = usb || strings.HasPrefix(item, "usb:")
			if id, ok := strings.CutPrefix(item, "model:"); ok {
				phone.Model = strings.ReplaceAll(id, "_", " ")
			}
		}
		if usb {
			phones = append(phones, phone)
		}
	}
	return phones
}

func usbRuntimeAvailable() bool {
	_, ok := run(2*time.Second, "python3", "-c", "import sys; sys.exit(sys.version_info < (3, 11))")
	return ok
}

func (s *System) usbStatus(serial string) USBStatus {
	if !usbRuntimeAvailable() {
		return USBStatus{Devices: []USBPhone{}}
	}
	out, ok := run(4*time.Second, "adb", "devices", "-l")
	status := USBStatus{Available: ok, Devices: parseUSBPhones(out)}
	for _, phone := range status.Devices {
		status.Ready = status.Ready || phone.Serial == serial && phone.State == "device"
	}
	if status.Ready {
		out, ok := run(3*time.Second, s.asteriskBin, "-rx", "module show like chan_android_usb")
		socket, err := os.Stat("/run/clawops-android-usb/outbound.sock")
		status.Running = ok && strings.Contains(out, "chan_android_usb.so") && strings.Contains(out, "Running") && !strings.Contains(out, "Not Running") &&
			err == nil && socket.Mode()&os.ModeSocket != 0
	}
	return status
}

func (s *Server) handlePhone(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Transport string `json:"transport"`
		Serial    string `json:"serial"`
	}
	if err := decodeJSONBody(r, &body); err != nil || (body.Transport != "bluetooth" && body.Transport != "usb") {
		writeErr(w, http.StatusBadRequest, "연결 방식을 선택하세요.")
		return
	}
	s.provisionMu.Lock()
	defer s.provisionMu.Unlock()
	p := s.cfg.Load()
	if body.Transport == "usb" && !usbRuntimeAvailable() {
		writeErr(w, http.StatusBadRequest, "Android USB 모드는 Python 3.11 이상에서 사용할 수 있습니다.")
		return
	}
	if p.usb() && body.Transport == "usb" && body.Serial == "" {
		body.Serial = p.USBSerial
	}
	if (p.usb() == (body.Transport == "usb")) && body.Serial == p.USBSerial {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if state := s.sys.ServiceStatus().Active; state == "active" || state == "activating" || state == "deactivating" {
		writeErr(w, http.StatusConflict, "서비스를 중지한 뒤 휴대폰 연결을 변경하세요.")
		return
	}
	if p.DID != "" || s.cfg.LoadVerification().VerifiedNumber != "" {
		writeErr(w, http.StatusConflict, "번호가 검증된 게이트웨이는 새 기기를 연결하기 전에 다시 등록해야 합니다.")
		return
	}
	if body.Serial != "" && (body.Transport != "usb" || !s.sys.usbStatus(body.Serial).Ready) {
		writeErr(w, http.StatusBadRequest, "USB로 연결하고 디버깅을 승인한 기기를 선택하세요.")
		return
	}
	p.PhoneTransport, p.USBSerial = body.Transport, body.Serial
	if _, err := s.cfg.Save(p); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
