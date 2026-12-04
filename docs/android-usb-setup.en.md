# Connect a Galaxy SIM to Mobile Gateway over USB

[한국어](android-usb-setup.md) · [Mobile Gateway installation guide (Korean)](mobile-gateway-install.md)

Mobile Gateway forwards incoming calls from a USB-connected Galaxy's cellular SIM to the AI agent selected in the KoreaAITel console. The live test used a **Galaxy S22 (SM-S901N), Android 16 / One UI 8.0, and a Linux ARM64 gateway**. Use a voice-enabled SIM and a USB data cable. Call audio support depends on the phone and firmware.

> Android USB calling requires **Mobile Gateway 0.1.9 or later**. Caller ID setup in the console requires **0.1.10 or later**. Use Linux with Python 3.11 or later, such as Debian 12 or Ubuntu 24.04.

```text
Caller → Galaxy SIM → USB-C cable → Mobile Gateway → KoreaAITel AI agent
```

## 1. Install the public package

Run the installer on the Linux gateway. It downloads the package for your architecture and verifies the release checksum.

```sh
curl -fsSL https://raw.githubusercontent.com/koreaaitel/mobile-gateway/main/scripts/install-release.sh | sudo sh
```

Note the address of the local gateway console printed by the installer.

## 2. Enable USB debugging on the Galaxy

1. Open **Settings → About phone → Software information** and tap **Build number** seven times. Unlock the phone if prompted.
2. Return to Settings and turn on **Developer options → USB debugging**.

<img src="images/android-usb/galaxy-build-number.png" alt="Build number in Galaxy S22 Software information" width="390">
<img src="images/android-usb/galaxy-usb-debugging.png" alt="USB debugging enabled in Galaxy S22 Developer options" width="390">

3. Connect the unlocked phone to the Linux host using the data cable. On the first connection to a new host, verify the host and approve **Allow USB debugging?** on the phone. [Samsung developer guide](https://developer.samsung.com/mobile/galaxy-sdk-getting-started.html) · [Android ADB documentation](https://developer.android.com/tools/adb)
4. Run `adb devices -l` with the account and ADB server used by the gateway. The phone should show as `device`. For `unauthorized`, check the phone for the approval prompt. If the list is empty, check the cable and Linux USB permissions.

## 3. Enroll the KoreaAITel mobile gateway

1. Select your organization in the [KoreaAITel console](https://platform.koreaaitel.com/) and open **Labs → Mobile Gateway → Register gateway**.
2. Open the local gateway console, normally at `http://<gateway-ip>:8088` from the same network. Enter the registration token in the first setup step.
3. Under **Phone connection**, select **Android USB** and choose the connected phone.
4. Follow the **Number verification** instructions and send the verification text from the connected SIM. After verification succeeds, select **Start service** and verify that the service is running and the gateway shows as **Active** in the KoreaAITel console.

![Android USB selected with the Galaxy in use](images/android-usb/gateway-usb.jpg)

![SIM verification complete with the number cropped out](images/android-usb/gateway-sim-verified.jpg)

## Show the incoming caller's number

After selecting the Galaxy under **Phone connection → Android USB**, choose **Install app and grant permissions** (앱 설치 및 권한 허용). The gateway uses ADB to install the bundled companion on that phone and requests the **Phone** and **Call logs** permissions. Make sure both show as granted. Use **Check permissions** (권한 확인) to confirm the status later.

![Android USB setup showing both Phone and Call logs permissions granted](images/android-usb/gateway-caller-id.jpg)

When upgrading an existing gateway, restart the service before verifying caller ID with a live call. Caller ID setup is optional for AI answering and two-way audio. If setup fails, unlock the Galaxy and check USB debugging authorization and the phone's installation policy. Caller ID requires a number provided by the carrier.

## 4. Route the SIM number to the AI agent

1. In the same console organization, open **Phone numbers → My numbers** and select the enrolled SIM number.
2. Under **Incoming calls**, choose **AI agent** and select the agent that should answer.
3. Save, refresh the page, and check that the selected agent persists.

![A managed AI agent selected as the incoming route](images/android-usb/kat-inbound-agent.jpg)

## Place calls and send messages through the API

Register and verify the SIM over Android USB with a gateway package and platform that support the API integration. If the gateway was enrolled with an older package, enroll again with a new token.

1. Pass the verified SIM number as \`From\` and a domestic number as \`To\` to \`POST /v1/accounts/{accountId}/calls\`. The existing agent, call flow, call status, and hangup interfaces apply.
2. In **Phone connection → Android USB**, select the option to allow SMS and LMS sending and forwarding of incoming messages to KoreaAITel. Select **Install app and grant permissions**, then check that SMS access is granted. On dual-SIM phones, select the verified SIM as the default for calls and texts.
3. Register the verified SIM as an approved SMS sender in the console. Send through \`POST /v1/accounts/{accountId}/messages\` with \`From\`, \`To\`, and \`Body\`. Use SMS or text-only LMS with no subject or attachment.
4. Incoming SMS and LMS appear in the console and Messages API. The existing \`message.received\` webhook applies. Android send success represents carrier acceptance, and recipient delivery is a separate outcome.


## 5. Verify with a live call

Leave the Galaxy plugged in and call its SIM number from another phone. Let the AI answer and listen for its greeting on the calling phone. Say a short test phrase and ask the agent to repeat it. When the call ends, verify that the console marks it **Completed** and that its channels have cleared in local Asterisk.

In the live test, the caller said that the test phrase was “green apple” and heard the AI repeat the fruit. The console recorded a completed 49-second call and the gateway returned to zero active calls and channels.

![Live transcript showing the caller's green-apple phrase and the AI response](images/android-usb/kat-test-transcript.jpg)
