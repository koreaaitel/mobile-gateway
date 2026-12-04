package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestUSBPhoneDiscovery(t *testing.T) {
	list := parseUSBPhones("List of devices attached\n" +
		"USB1 device usb:2-1 model:Galaxy_S22\n" +
		"USB2 unauthorized usb:2-2\n" +
		"emulator-5554 device usb:fake model:Emulator\n" +
		"192.0.2.3:5555 device model:WiFi\n")
	if len(list) != 2 || list[0].Serial != "USB1" || list[0].Model != "Galaxy S22" || list[1].State != "unauthorized" {
		t.Fatalf("unexpected USB devices: %+v", list)
	}
}

func TestProvisioningUsesOnlySelectedTransport(t *testing.T) {
	dir := t.TempDir()
	for file, content := range map[string]string{
		"extensions.conf.tmpl":  "Dial({{PHONE_DIAL}})\n",
		"chan_mobile.conf.tmpl": "[phone]\naddress={{PHONE_MAC}}\n",
		"android_usb.conf.tmpl": "[general]\ncontext=mobile-in\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p := Provisioning{PhoneTransport: "usb", DID: "01055550100", TunnelIP: "10.1.0.2", KamailioIP: "10.1.0.3"}
	if !slices.Equal(p.missing(), []string{"usb_serial"}) {
		t.Fatalf("wrong USB requirements: %v", p.missing())
	}
	p.USBSerial = "USB1"
	if _, err := renderProvisioning(dir, p); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	var mapping map[string]string
	if err := json.Unmarshal([]byte(read(usbDeviceMap)), &mapping); err != nil || len(mapping) != 1 || mapping["phone"] != p.USBSerial {
		t.Fatalf("wrong ADB device mapping: %v, %v", mapping, err)
	}
	if !strings.Contains(read("extensions.conf"), "Dial(AndroidUSB/phone/") || strings.Contains(read("chan_mobile.conf"), "[phone]") {
		t.Fatal("USB mode did not disable the Bluetooth device")
	}
	p.PhoneTransport = ""
	p.PhoneMAC, p.AdapterMAC, p.HFPPort = "11:22:33:44:55:66", "AA:BB:CC:DD:EE:FF", 8
	if _, err := renderProvisioning(dir, p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read("extensions.conf"), "Dial(Mobile/phone/") {
		t.Fatal("legacy Bluetooth dialplan was not restored")
	}
	for _, file := range []string{usbDeviceMap, "android_usb.conf"} {
		if _, err := os.Stat(filepath.Join(dir, file)); !os.IsNotExist(err) {
			t.Fatalf("Bluetooth mode left stale USB config: %s", file)
		}
	}
}

func TestCallerIDPermissionResponse(t *testing.T) {
	status := callerIDStatus{Installed: true, Bundled: true}
	for _, tc := range []struct {
		json           string
		phone, log, ok bool
	}{
		{`{"phone":true,"call_log":false,"bundled":false}`, true, false, true},
		{`{"phone":false,"call_log":true}`, false, true, true},
		{`{"phone":true}`, false, false, false},
		{`{"phone":"true","call_log":true}`, false, false, false},
	} {
		next := status
		output := "Result: Bundle[{payload=" + base64.RawURLEncoding.EncodeToString([]byte(tc.json)) + "}]"
		if decoded := decodeCallerIDStatus(output, &next); decoded != tc.ok || next.Phone != tc.phone || next.CallLog != tc.log || !next.Bundled || !next.Installed {
			t.Fatalf("unexpected permission result for %s: %+v (parsed %t)", tc.json, next, decoded)
		}
	}
}
