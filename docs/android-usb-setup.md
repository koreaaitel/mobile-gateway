# Mobile Gateway에 갤럭시를 Android USB로 연결하기

[English](android-usb-setup.en.md) · [Mobile Gateway 설치 가이드](mobile-gateway-install.md) · [한국AI통신 콘솔](https://platform.koreaaitel.com/)

갤럭시의 셀룰러 SIM을 USB 데이터 케이블로 Linux 장비에 연결합니다. Mobile Gateway가 SIM 번호로 걸려 온 전화를 한국AI통신으로 전달하고, 콘솔에서 지정한 AI 에이전트가 받습니다. 휴대폰 연결 방식으로 **Android USB**를 사용하므로 블루투스 페어링은 필요 없습니다.

```text
다른 전화기 → 갤럭시 SIM → USB-C 케이블 → Mobile Gateway → 한국AI통신 AI 에이전트
```

> Android USB 통화는 **Mobile Gateway 0.1.9 이상**, 관리 화면의 발신번호 보조 앱 설치와 권한 설정은 **0.1.10 이상**에서 사용할 수 있습니다.

## 1. 준비물

- Python 3.11 이상이 제공되는 Linux 장비. Debian 12 또는 Ubuntu 24.04를 사용할 수 있습니다.
- 음성 통화가 되는 SIM이 꽂힌 Android 휴대폰과 USB 데이터 케이블
- **실험실 → 모바일 게이트웨이**에 접근할 수 있는 한국AI통신 조직과 통화를 받을 AI 에이전트

실통화는 **갤럭시 S22(SM-S901N), Android 16·One UI 8.0, Linux ARM64**에서 검증했습니다. 통화 오디오 리디렉션은 Android 13 이상에서 기종과 펌웨어에 따라 지원 여부가 달라집니다.

## 2. 공개 패키지 설치하기

게이트웨이 Linux에서 다음 설치 명령을 실행합니다. 설치기가 GitHub Releases에서 해당 아키텍처의 패키지와 체크섬을 내려받아 검증합니다.

```sh
curl -fsSL https://raw.githubusercontent.com/koreaaitel/mobile-gateway/main/scripts/install-release.sh | sudo sh
```

터미널에 표시되는 로컬 관리 화면 주소를 확인합니다.

## 3. 갤럭시에서 USB 디버깅 켜기

1. 갤럭시에서 **설정 → 휴대전화 정보 → 소프트웨어 정보**를 엽니다. **빌드번호**를 일곱 번 누르고 잠금 해제를 요청하면 인증합니다.
2. 설정 첫 화면으로 돌아가 **개발자 옵션 → USB 디버깅**을 켭니다.
3. 휴대폰 잠금을 풀어 둔 채 Linux 장비에 데이터 케이블로 연결합니다. 새 호스트에 처음 연결하면 휴대폰에 **USB 디버깅을 허용하시겠습니까?**가 표시됩니다. 연결한 장비를 확인하고 허용합니다. [Samsung 설정 안내](https://developer.samsung.com/mobile/galaxy-sdk-getting-started.html) · [Android ADB 안내](https://developer.android.com/tools/adb)

<img src="images/android-usb/galaxy-build-number.png" alt="갤럭시 S22 소프트웨어 정보의 빌드번호" width="390">
<img src="images/android-usb/galaxy-usb-debugging.png" alt="갤럭시 S22 개발자 옵션에서 USB 디버깅을 켠 상태" width="390">

## 4. Mobile Gateway에 SIM 등록하기

1. [한국AI통신 콘솔](https://platform.koreaaitel.com/mobile-gateways)에서 조직을 선택하고 **실험실 → 모바일 게이트웨이 → 게이트웨이 등록**을 엽니다. 등록 토큰을 발급합니다.
2. Linux 장비의 Mobile Gateway 관리 화면을 엽니다. 기본 주소는 같은 네트워크에서 `http://<게이트웨이-IP>:8088`입니다. 첫 등록 단계에 토큰을 입력해 조직에 연결합니다.
3. **휴대폰 연결 → Android USB**를 선택합니다. 기기 목록에서 연결한 갤럭시를 골라 **이 기기 사용**을 누릅니다. 설정이 적용되면 **사용 중**으로 표시됩니다.

![Mobile Gateway에서 Android USB를 선택하고 갤럭시가 사용 중인 화면](images/android-usb/gateway-usb.jpg)

4. **번호 검증**을 열고, 이 갤럭시의 SIM에서 화면에 안내된 번호로 인증 코드를 문자로 보냅니다. **번호 검증 완료**가 표시되면 **서비스 시작**을 누릅니다.
5. 관리 화면의 **서비스 → 동작 중**과 한국AI통신 콘솔의 모바일 게이트웨이 **활성** 상태를 확인합니다.

![실제 번호를 공개하지 않은 SIM 번호 검증 완료 화면](images/android-usb/gateway-sim-verified.jpg)

## 수신 발신번호 표시 설정

통화 기록에 전화를 건 사람의 번호를 표시하려면 **휴대폰 연결 → Android USB**에서 갤럭시를 선택한 뒤 **앱 설치 및 권한 허용**을 누릅니다. 게이트웨이가 패키지에 포함된 보조 앱을 선택한 갤럭시에 ADB로 설치하고, **전화**와 **통화기록** 권한을 요청합니다. 화면에 두 권한이 **허용됨**으로 표시되는지 확인하세요. 나중에 상태를 확인하려면 **권한 확인**을 누릅니다.

![Android USB 관리 화면에서 전화와 통화기록 권한을 확인한 결과](images/android-usb/gateway-caller-id.jpg)

기존 게이트웨이를 업데이트했다면 **서비스 시작 → 재시작**으로 새 버전을 적용한 뒤 실제 전화로 발신번호를 확인하세요. 이 단계는 선택 사항입니다. AI 착신과 양방향 음성은 이 단계 없이도 이용할 수 있습니다. 설치나 권한 설정이 실패하면 갤럭시 잠금을 풀고 USB 디버깅 승인 상태와 기기의 앱 설치 정책을 확인하세요. 통신사가 발신번호를 제공하는 통화에서 번호를 표시할 수 있습니다.

## 5. SIM 번호로 오는 전화를 AI 에이전트에 연결하기

1. 게이트웨이를 등록한 조직에서 **전화번호 → 내 번호**를 열고 검증한 SIM 번호를 선택합니다.
2. **수신 통화 → 받는 방식 → AI 에이전트**를 선택합니다.
3. 전화를 받을 에이전트를 고르고 **저장**합니다. 새로고침해 선택이 유지되는지 확인합니다.

![수신 통화의 AI 에이전트 설정 화면](images/android-usb/kat-inbound-agent.jpg)

## 6. 실제 전화로 확인하기

다른 전화기로 SIM 번호에 전화를 겁니다. 갤럭시에서 직접 받지 않은 상태로 발신 전화기에서 AI 첫인사가 들리는지 확인합니다. 짧은 문장을 말하고 AI에 되물어 양쪽 음성이 모두 전달되는지 확인합니다. 통화가 끝나면 **통화 기록**에서 해당 통화가 **완료**됐는지 확인합니다.

실기기 시험에서는 AI가 자동으로 받았습니다. 발신자가 “시험 문구는 초록 사과입니다”라고 말하자 AI가 같은 과일을 답했고, 발신 전화기에서도 답변이 들렸습니다. 콘솔에 49초 통화가 완료로 기록됐으며 게이트웨이의 통화 채널도 정리됐습니다.

![실제 착신 시험에서 발신자의 문구와 AI 답변이 기록된 전사](images/android-usb/kat-test-transcript.jpg)

## API로 전화 걸고 문자 보내기

API 연동을 지원하는 패키지와 플랫폼이 설치된 환경에서 Android USB로 번호 검증을 완료합니다. 이전 버전에서 등록한 게이트웨이는 새 등록 토큰으로 다시 등록해야 합니다.

1. 통화 발신은 \`POST /v1/accounts/{accountId}/calls\`의 \`From\`에 검증된 010 번호를 넣습니다. \`To\`는 국내 전화번호입니다. 기존 \`AgentId\`, \`Url\`, \`CallFlowId\` 사용법과 통화 조회·종료 API를 그대로 사용합니다.
2. 문자 기능을 쓰려면 **휴대폰 연결 → Android USB**에서 **SMS·LMS 발송 및 착신 문자를 한국AI통신에 기록하도록 허용**을 선택하고 **앱 설치 및 권한 허용**을 누릅니다. **권한 확인**에서 문자 권한이 **허용됨**인지 확인합니다. 듀얼 SIM 휴대폰의 기본 문자·통화 SIM은 검증한 SIM으로 지정합니다.
3. 검증한 010 번호를 콘솔에서 문자 발신번호로 등록해 승인을 받은 뒤, \`POST /v1/accounts/{accountId}/messages\`에 \`From\`, \`To\`, \`Body\`를 전달합니다. \`Type\`은 \`sms\` 또는 제목·첨부가 없는 \`lms\`를 사용할 수 있습니다.
4. 갤럭시가 받은 SMS·LMS는 콘솔 **문자 기록**과 Messages 조회 API에 나타납니다. 기존 \`message.received\` 웹훅을 사용할 수 있습니다. 통신사 접수와 상대 단말 배송은 별도 상태입니다.


## 연결이 안 될 때

| 증상 | 확인할 항목 |
| --- | --- |
| **휴대폰 연결**에 **Android USB**가 없음 | 패키지가 0.1.9 이상인지 확인하고 페이지를 새로고침합니다. |
| **Android USB**는 보이지만 기기가 없음 | 데이터 케이블, 갤럭시 잠금, USB 디버깅 승인 상태를 확인합니다. 게이트웨이가 사용하는 ADB 환경에서 `adb devices -l`을 실행했을 때 `unauthorized`라면 갤럭시에서 USB 디버깅 허용 창을 확인합니다. |
| 갤럭시에 벨은 울리지만 AI가 받지 않음 | 게이트웨이의 **동작 중**, 콘솔의 **활성**, SIM 번호 검증, 해당 번호의 **수신 통화** 설정을 확인합니다. |
| 통화는 받지만 한쪽 소리가 들리지 않음 | 실제 통화에서 첫인사와 사용자 음성 전사를 각각 확인합니다. **진단 로그**에서 USB 연결 상태를 확인하고 같은 기종과 펌웨어의 통화 오디오 지원 여부를 확인합니다. |
