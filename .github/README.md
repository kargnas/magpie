# magpie 한국어판

[yetone/magpie](https://github.com/yetone/magpie)를 한국어로 옮긴 비공식 배포판입니다. 원본을 매일 따라가고, 화면·트레이·알림을 한국어로 보여 주며, 이 저장소가 서명한 릴리스로 스스로 업데이트합니다. 기능과 사용법은 원본과 같으므로 [원본 README](../README.md)와 [문서](https://usemagpie.ai/docs/start)를 보세요.

## 설치

[kargnas/magpie-releases](https://github.com/kargnas/magpie-releases/releases/latest)에서 운영체제에 맞는 파일을 받습니다. 설치하면 Settings › General › Language에서 한국어를 고를 수 있고, 시스템 언어가 한국어면 처음부터 한국어로 열립니다.

## 공식 magpie와의 관계

- 한국어판은 공식 앱을 **대체**합니다. 설정 폴더와 게이트웨이 포트(3425)를 공식 앱과 같이 쓰므로, 한 번에 하나만 실행하세요.
- macOS 번들 ID는 `as.kargn.magpie`입니다. 그래서 macOS가 권한(로컬 네트워크, 자동화 등)을 처음부터 다시 물을 수 있습니다.
- 업데이트는 GitHub의 kargnas/magpie-releases에서만 받고, 이 저장소의 서명 키로 서명된 릴리스만 설치합니다. 공식 설치 스크립트나 공식 Homebrew로 다시 설치하면 공식 앱으로 돌아갑니다.
- 라우팅 그룹 공유, 플러그인 목록, 아이콘처럼 usemagpie.ai가 제공하는 서비스는 공식 앱과 똑같이 씁니다.

## 저장소 구조

| 위치 | 내용 |
|---|---|
| `main` | 원본이 daily 채널로 고른 버전에 한국어 변경을 더한 브랜치 |
| `upstream` | 마지막으로 합친 원본 버전. 손대지 않습니다. |
| `ko/dict` | 한국어 사전(영어 원문 → 한국어). `main`의 `i18n.js`에는 한국어를 넣지 않습니다. |
| `v<원본 버전>-ko.<k>` 태그 | 사전을 넣은 릴리스 커밋. 예: `v0.1.6059-ko.1`은 원본 v0.1.6059의 첫 한국어 빌드 |

에이전트가 지킬 규칙은 [ko/AGENTS.md](../ko/AGENTS.md), 번역 규칙은 [ko/TRANSLATE.md](../ko/TRANSLATE.md)에 있습니다.

## 원본 따라가기 (스케줄러)

`upstream` 원격(yetone/magpie)과 `origin` 원격(kargnas/magpie)이 있는 클론의 `main`에서 실행합니다. 관리자 Mac의 T3 Code 예약 작업("magpie 한국어판 동기화")이 이 절차 전체를 주기적으로 돌립니다.

```bash
node ko/sync.mjs            # 원본 daily 선택을 main에 합치고 빌드를 확인한 뒤 push
```

| 종료 코드 | 뜻 | 다음 단계 |
|---|---|---|
| 0 | 합치기 끝, 번역 완료 | 출력된 `node ko/release.mjs <버전>`을 실행합니다. 이미 릴리스된 버전이면 할 일이 없습니다. |
| 10 | 합치기 끝, 번역 필요 | `ko-missing.json`을 번역해 `node ko/i18n.mjs merge <파일>`로 넣고 main에 커밋·push한 뒤 다시 실행합니다. |
| 20 | 충돌 또는 빌드 실패 | 아무것도 push하지 않았습니다. 출력된 파일을 직접 해결합니다. |

`node ko/release.mjs <버전>`은 사전을 넣은 커밋에 `v<버전>-ko.<k>` 태그를 달아 push합니다. kargnas/magpie-releases가 새 태그를 찾아 빌드·서명·공개합니다. 한국어만 고친 재릴리스도 같은 명령이며, `k`가 하나 올라갑니다.

## 전부 지우고 다시 적용하기

한국어 변경은 `ko/` 폴더, `.github/README.md`, 그리고 원본 파일의 작은 diff입니다.

```bash
git clone https://github.com/yetone/magpie.git magpie-fresh && cd magpie-fresh
git checkout v<원본 버전>
git -C ../magpie diff upstream main -- . ':!ko' ':!.github/README.md' > ../ko-layer.patch
git apply --3way ../ko-layer.patch
cp -R ../magpie/ko .
cp ../magpie/.github/README.md .github/
node ko/i18n.mjs status
```

## 라이선스

원본과 같은 MIT입니다. 한국어 번역의 상당 부분은 [devonlyian/magpie](https://github.com/devonlyian/magpie)의 번역(MIT)을 바탕으로 했습니다.
