# Connect a Galaxy SIM to Mobile Gateway over USB

[한국어](android-usb-setup.md) · [Mobile Gateway installation guide (Korean)](mobile-gateway-install.md)

Mobile Gateway forwards incoming calls from a USB-connected Galaxy's cellular SIM to the AI agent selected in the KoreaAITel console. The live test used a **Galaxy S22 (SM-S901N), Android 16 / One UI 8.0, and a Linux ARM64 gateway**. Use a voice-enabled SIM and a USB data cable. Call audio support depends on the phone and firmware.

> This guide covers a Mobile Gateway test build that includes **Android USB**. The public package currently documented in the installation guide uses Bluetooth. To follow the USB procedure, start with a build that shows **Android USB** under **Phone connection**.

```text
Caller → Galaxy SIM → USB-C cable → Mobile Gateway → KoreaAITel AI agent
```

## 1. Enable USB debugging on the Galaxy

1. Open **Settings → About phone → Software information** and tap **Build number** seven times. Unlock the phone if prompted.
2. Return to Settings and turn on **Developer options → USB debugging**.

<img src="images/android-usb/galaxy-build-number.png" alt="Build number in Galaxy S22 Software information" width="390">
<img src="images/android-usb/galaxy-usb-debugging.png" alt="USB debugging enabled in Galaxy S22 Developer options" width="390">

3. Connect the unlocked phone to the Linux host using the data cable. On the first connection to a new host, verify the host and approve **Allow USB debugging?** on the phone. [Samsung developer guide](https://developer.samsung.com/mobile/galaxy-sdk-getting-started.html) · [Android ADB documentation](https://developer.android.com/tools/adb)
4. Run `adb devices -l` with the account and ADB server used by the gateway. The phone should show as `device`. For `unauthorized`, check the phone for the approval prompt. If the list is empty, check the cable and Linux USB permissions.

## 2. Enroll the KoreaAITel mobile gateway

1. Select your organization in the [KoreaAITel console](https://platform.koreaaitel.com/) and open **Labs → Mobile Gateway → Register gateway**.
2. Open the local gateway console, normally at `http://<gateway-ip>:8088` from the same network. Enter the registration token in the first setup step.
3. Under **Phone connection**, select **Android USB** and choose the connected phone.
4. Follow the **Number verification** instructions and send the verification text from the connected SIM. After verification succeeds, select **Start service** and verify that the service is running and the gateway shows as **Active** in the KoreaAITel console.

![Android USB selected with the Galaxy in use](images/android-usb/gateway-usb.jpg)

![SIM verification complete with the number cropped out](images/android-usb/gateway-sim-verified.jpg)

## 3. Route the SIM number to the AI agent

1. In the same console organization, open **Phone numbers → My numbers** and select the enrolled SIM number.
2. Under **Incoming calls**, choose **AI agent** and select the agent that should answer.
3. Save, refresh the page, and check that the selected agent persists.

![A managed AI agent selected as the incoming route](images/android-usb/kat-inbound-agent.jpg)

## 4. Verify with a live call

Leave the Galaxy plugged in and call its SIM number from another phone. Let the AI answer and listen for its greeting on the calling phone. Say a short test phrase and ask the agent to repeat it. When the call ends, verify that the console marks it **Completed** and that its channels have cleared in local Asterisk.

In the live test, the caller said that the test phrase was “green apple” and heard the AI repeat the fruit. The console recorded a completed 49-second call and the gateway returned to zero active calls and channels.

![Live transcript showing the caller's green-apple phrase and the AI response](images/android-usb/kat-test-transcript.jpg)
