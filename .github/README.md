# magpie (kargnas 배포판)

[yetone/magpie](https://github.com/yetone/magpie)의 코드를 그대로 따라가면서, 이 저장소가 서명한 릴리스로 스스로 업데이트하는 비공식 배포판입니다. 기능과 사용법은 원본과 같으므로 [원본 README](../README.md)와 [문서](https://usemagpie.ai/docs/start)를 보세요.

## 설치

[kargnas/magpie-releases](https://github.com/kargnas/magpie-releases/releases/latest)에서 운영체제에 맞는 파일을 받습니다. 시스템 언어가 한국어면 처음부터 한국어로 열리고, 언어는 Settings › General › Language에서 바꿀 수 있습니다.

## 공식 magpie와의 관계

- 이 배포판은 공식 앱을 **대체**합니다. 설정 폴더와 게이트웨이 포트(3425)를 공식 앱과 같이 쓰므로 한 번에 하나만 실행하세요.
- Windows에 공식 앱이 설치되어 있으면 먼저 종료하고 설치 폴더(기본값 `%LOCALAPPDATA%\Programs\magpie`)를 지우세요. 남아 있으면 이 배포판을 열어도 버전이 더 높은 공식 앱이 대신 열립니다.
- macOS 앱 식별자는 `as.kargn.magpie`입니다. 공식 앱에서 옮겨 오면 macOS가 권한(로컬 네트워크, 자동화 등)을 처음부터 다시 물을 수 있습니다.
- 업데이트는 GitHub의 kargnas/magpie-releases에서만 받고, 이 저장소의 키로 서명된 릴리스만 설치합니다. 그래서 설정에 "업데이트 소스"를 고르는 줄이 없습니다. 공식 설치 스크립트나 공식 Homebrew로 다시 설치하면 공식 앱으로 돌아갑니다.
- 라우팅 그룹 공유, 플러그인 목록, 아이콘처럼 usemagpie.ai가 제공하는 서비스는 공식 앱과 똑같이 씁니다.

## 저장소 구조

- `main`: yetone/magpie의 `main`에 자동 업데이트에 필요한 변경과 원본에 아직 없는 수정을 얹은 브랜치입니다.
- `v<원본 버전>-ko.<k>` 태그: 릴리스한 커밋입니다. `v0.1.6465-ko.1`은 원본 v0.1.6465로 만든 첫 릴리스입니다.
- [AGENTS-fork.md](../AGENTS-fork.md): 원본과 다른 점, 원본을 합치는 순서, 릴리스하는 방법을 적은 문서입니다.

## 라이선스

원본과 같은 MIT입니다.
