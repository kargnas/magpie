# kargnas/magpie가 원본과 다른 점

`kargnas/magpie`의 `main`은 [yetone/magpie](https://github.com/yetone/magpie)의 `main`에, 설치된 앱이 계속 스스로 업데이트하는 데 필요한 변경과 원본에 아직 없는 수정을 얹은 브랜치입니다. 원본과 다른 점은 모두 아래 목록에 있습니다. 그 밖의 코드에는 원본의 `AGENTS.md`, `LESSONS.md`, `docs/`가 그대로 적용됩니다.

- 운영 브랜치: main
- 받는 대상: upstream/main
- 마지막으로 합친 원본: `ce91a29fdac3b7e8c66d392491fd23f194cc27b8` (v0.1.7212와 그 뒤 커밋 2개)
- PR 머지 방식: merge commit
- push 담당: 작업 브랜치 하나는 한 작업이 커밋부터 머지까지 맡습니다.

## 지킬 것

- 새 값과 코드는 원본에 없는 파일에 두고, 원본 파일은 그 값을 가리키는 한 줄만 고칩니다.
- 원본의 주석, 코드 모양, 테스트는 그대로 둡니다. 이 저장소가 일부러 다르게 동작하는 곳의 테스트만 고칩니다.
- 원본과 다른 점을 더하거나 빼면 아래 목록도 같은 커밋에서 고칩니다.
- 이 저장소의 GitHub Actions는 꺼져 있습니다. `.github/workflows/test.yml`이 하는 검사를 직접 돌리고 결과를 PR에 적습니다. 빌드와 게시는 [kargnas/magpie-releases](https://github.com/kargnas/magpie-releases)의 `release.yml`이 합니다.

## 원본과 다른 점

### 업데이트를 받는 곳과 서명 키

- 목적: 설치된 앱은 kargnas/magpie-releases의 릴리스만 받습니다. 원본의 값으로 돌아가면 앱이 업데이트를 받지 못하거나 거부하므로, 설치된 앱이 있는 동안 유지합니다.
- 구현: 값은 `internal/update/edition.go`에 모여 있습니다. `fallback.go`(릴리스와 채널 저장소), `attest.go`(빌드 증명 저장소), `signed.go`(서명 키), `source.go`(출처 고정), `notes.go`(릴리스 페이지)가 그 값을 씁니다. usemagpie.ai는 원본의 빌드를 안내하므로 출처를 GitHub로 고정했습니다. `internal/cli/update_cli.go`는 고정된 출처를 말하고, 설정 화면은 `internal/gui/api.go`의 `updateSourcePinned`를 받아 `internal/gui/assets/updatesource.js`에서 업데이트 소스를 고르는 줄을 숨기고 GitHub에서 받는다고 말합니다. 직접 내려받으라고 안내하는 오류 문구(`blocked.go`, `update_cli.go`)는 usemagpie.ai 대신 이 저장소의 릴리스(`DownloadPage`)를 가리킵니다.
- 서명 키: 첫 번째는 `release.yml`이 서명하는 키이고, 두 번째는 오프라인에 보관하는 예비 키입니다. 키를 바꾸는 릴리스는 설치된 앱이 이미 믿는 키로 서명해야 하므로 두 키를 한 번에 바꾸지 않습니다. 예비 키로 서명하려면 kargnas/magpie-releases의 `UPDATE_SIGNING_KEY` 시크릿과 `release.yml`의 `EXPECTED_PUBLIC`도 그 키로 바꿔야 합니다.
- 테스트: `internal/update/edition_test.go`가 원본의 테스트에는 원본의 값을 돌려주고, 이 저장소의 값은 따로 검사합니다. 원본이 자기 릴리스 저장소(`yetone/magpie-releases`), 채널 저장소(`"yetone/magpie"`), 앱 식별자(`com.yetone.magpie`)를 `build/`나 `internal/`의 다른 `.go`, `.js`, `.html`, `.plist` 파일에 새로 적어도 `TestEditionIsNamedEverywhere`가 실패합니다. `internal/gui/whatsnew_fail_test.go`와 `internal/cli/update_mirror_source_test.go`는 원본의 값을 기대하던 줄만 고쳤습니다. `testdata/signed-sample.sig`와 `signed-sample-backup.sig`는 두 키로 서명한 표본입니다.
- 원본 이슈·PR 검색(2026-12-23): `"update source" fork`, `"signing key" fork`, `releaseRepo`로 찾은 것 가운데 이 변경을 대신할 것은 없습니다. #6263(업데이트 출처를 사용자가 정하기)은 열려 있지만 빌드에 고정하는 기능은 아닙니다. #6347(Sigstore 루트가 바뀌면 설치된 앱이 업데이트를 모두 거부하는 문제)은 이 저장소의 앱에도 해당합니다.
- 확인: `go test -tags nogui -run Edition ./internal/update`와 `go test -tags nogui -run TestUpdateMirrorSaysTheSource ./internal/cli`가 통과합니다. `grep -Fq "s.UpdateSourcePinned = update.PinnedSource" internal/gui/api.go`, `grep -Fq "(s.updateSourcePinned) return" internal/gui/assets/updatesource.js`, `grep -Fq "s.updateSourcePinned || s.updateSource" internal/gui/assets/updatesource.js`, `grep -Fq "switch update.Source()" internal/cli/update_cli.go`가 성공합니다.

### 앱 식별자

- 목적: macOS는 식별자가 같아야 같은 앱의 업데이트로 보고 권한을 이어 줍니다. 설치된 앱의 식별자는 `as.kargn.magpie`입니다.
- 구현: `build/darwin/Info.plist`의 `CFBundleIdentifier`와 `CFBundleURLName`, `internal/gui/instance_darwin.go`의 `open -b`입니다. `build/darwin/entitlements_test.go`는 `Info.plist`를 제대로 읽었는지 식별자로 확인하므로 같이 고칩니다. 로그인 항목과 백그라운드 서비스의 이름(`com.yetone.magpie`, `com.yetone.magpie.serve`)은 원본대로 둡니다.
- 원본 이슈·PR 검색(2026-12-23): `"bundle identifier"`와 `CFBundleIdentifier`로 찾은 것은 모두 다른 내용입니다.
- 확인: `go test -tags nogui -run TestEditionAppIdentifier ./internal/update`와 `go test ./build/darwin`이 통과합니다.

### 버전 번호

- 목적: 버전은 `<원본 버전>-ko.<k>`입니다(예: `0.1.6465-ko.1`). 설치된 앱이 이 순서로 새 버전을 알아보므로 형식을 바꾸지 않습니다.
- 구현: 버전을 비교하면 `0.1.6465-ko.1`은 `0.1.6465`보다 낮은 버전입니다. 그래서 원본의 버전과 비교하는 `internal/plugin/needs.go`는 `update.UpstreamVersion`(`internal/update/edition.go`)을 거칩니다. 릴리스 태그가 `main`의 커밋에 붙으므로 그 뒤 커밋의 소스 빌드는 `0.1.6465-ko.1-3-g0bcb2cc`가 됩니다. `internal/update/update.go`의 `describe`가 이것도 소스 빌드로 보아 스스로 업데이트하지 않게 합니다. `Makefile`의 `WINVER`는 Windows 실행 파일의 버전을 `0.1.6465.1`로 적습니다. `-ko.<k>`가 빠지면 Windows가 `ko.2`를 `ko.1`과 같은 버전으로 보아 새 파일을 지웁니다. `internal/gui/assets/app.js`는 설정의 "새로운 기능"과 "새로운 기능 표시 시점" 줄을 이 형식의 버전에서도 보여 줍니다. 원본이 app.js의 크기 한도를 0바이트까지 맞춰 두는 일이 잦으므로, 이 줄은 원본보다 길어지면 안 됩니다.
- 원본 이슈·PR 검색(2026-12-23): `version suffix pre-release`, `"git describe" version`, `WINVER`로 찾은 것은 다른 내용입니다. `plugin needs magpie`로 나온 #6730은 원본의 버전끼리 비교하는 이야기입니다.
- 확인: `go test -tags nogui -run Edition ./internal/update ./internal/plugin`이 통과하고, `make -n release-windows VERSION=0.1.6465-ko.2 | grep -Fq -- '--file-version "0.1.6465.2"'`가 성공합니다.

### WebView2 안내의 한국어

- 목적: Windows에서 창을 열지 못했을 때 나오는 안내입니다. 이 저장소가 쓰던 한국어 문구 가운데 이것만 원본에 없습니다. 원본에 한국어가 들어가면 이 항목을 뺍니다.
- 구현: `internal/gui/webview2.go`의 `webView2FailedNotice`입니다.
- 원본 이슈·PR 검색(2026-12-23): `WebView2 Korean`과 `webView2FailedNotice`로 찾은 것 가운데 이 문구를 다룬 것은 없습니다.
- 확인: `grep -Fq 'magpie 창을 열지 못했어요' internal/gui/webview2.go`가 성공합니다.

### 라우팅 모델의 Ultracode

- 목적: zgap이나 라우팅 그룹의 모델(`zgap/…`, `group/…`, `auto/…`)로 Claude Code를 쓸 때도 Ultracode가 켜지게 합니다. 원본이 같은 수정을 넣으면 그 부분을 뺍니다.
- 구현: 세 곳입니다. 새 코드는 `internal/agent/ultracode.go`와 `internal/gateway/ultracode.go`에 있고, 원본 파일은 곳마다 한 줄만 고쳤습니다.
  - `internal/agent/t3code.go`의 `t3Capabilities`가 `t3Ultracode`를 불러, magpie가 T3 Code에 만드는 인스턴스의 모델에 Ultracode 스위치를 붙입니다. T3 Code는 스위치가 보이는 모델에만 값을 보냅니다. 스위치가 붙는 모델은 Claude Code에 `xhigh_effort`를 알리는 모델(`claudeCapabilities`)과 같습니다.
  - `internal/agent/rewire.go`의 `setAgain`이 게이트웨이 주소가 바뀔 때 `capsRecord`로 끝나는 기록도 새 값으로 남깁니다. 이전 값으로 되돌리면 magpie가 쓴 `CLAUDE_CODE_MODEL_CAPABILITIES`가 사용자의 값으로 읽혀서, 그 뒤에 추가한 모델이 목록에 들어가지 않습니다.
  - `internal/gateway/claude_subscription.go`의 `taskOrAgentMsg`가 `ultracodeSwitched`도 찾습니다. 도구를 중단한 직후에 Ultracode를 켜거나 끄면 Claude Code가 보내는 안내문을, Claude 구독으로 도는 실행에 전합니다.
- 테스트: `internal/agent/ultracode_test.go`와 `internal/gateway/ultracode_test.go`입니다. 원본의 `TestT3CodeEfforts`(`internal/agent/t3code_test.go`)는 모르는 항목을 만나면 실패하므로, 스위치를 지나치는 한 줄만 넣었습니다.
- 원본 이슈·PR 검색(2026-12-24): `ultracode`, `"T3 Code" ultracode`, `CLAUDE_CODE_MODEL_CAPABILITIES`로 찾았습니다. #4601(T3 Code에서 magpie의 모델에 Ultracode가 없음)이 열려 있습니다. 12월 23일에 댓글로 올라온 패치는 Claude 이름의 모델에만 Reasoning 선택지로 넣으므로 `group/…` 모델은 다루지 않습니다. 원본이 #4601을 고치면 스위치가 두 번 생기지 않는지 확인하고 `t3Ultracode`를 뺍니다. 나머지 두 곳은 다룬 이슈나 PR이 없어서, 원본에 [#11283](https://github.com/yetone/magpie/issues/11283)으로 알렸습니다(2026-12-24). 원본 `main` 위에 세 곳의 수정만 얹은 브랜치 `fix/ultracode-upstream`을 그 이슈에 링크했습니다. 같은 정규식(`taskOrAgentMsg`)을 다루는 #11278도 열려 있습니다. 원본이 #11283의 수정을 넣으면 그 부분을 이 저장소에서 뺍니다.
- 확인: `go test -tags nogui -run 'TestT3CodeUltracodeSwitch|TestPortMoveKeepsClaudeCapabilities|TestT3CodeEfforts' ./internal/agent`와 `go test -tags nogui -run TestClaudeUltracodeSwitchGoesOnWithTheResults ./internal/gateway`가 통과합니다.

### 릴리스 도구와 저장소 첫 화면

- 목적: `ko/release.mjs`는 `main`의 끝에 릴리스 태그를 붙입니다. `.github/README.md`는 GitHub가 원본의 `README.md`보다 먼저 보여 주는 한국어 첫 화면입니다. `AGENTS.md`의 첫 문단은 에이전트를 이 문서로 보냅니다.
- 확인: `node --test ko/release.test.mjs`가 통과하고 `grep -Fq AGENTS-fork.md AGENTS.md`가 성공합니다.

## 원본 합치기

별도 worktree에서 작업 브랜치를 만들어 합칩니다. 끝나면 worktree와 브랜치를 지워야 다음에 같은 명령을 다시 쓸 수 있습니다.

```bash
git remote add upstream https://github.com/yetone/magpie.git   # 처음 한 번만
git fetch origin main
git fetch --no-tags upstream main
git worktree add --no-track -b merge-upstream ../magpie-merge origin/main
cd ../magpie-merge
git merge --no-ff --no-commit upstream/main
```

1. 충돌은 직접 풉니다. 원본의 변경을 살리고 위 목록의 값만 남깁니다.
2. 충돌 없이 합쳐졌어도 위 목록의 확인 명령을 모두 실행합니다.
3. 이 문서의 "마지막으로 합친 원본"을 고치고 커밋합니다. 버전은 `git ls-remote --tags upstream | grep -F "$(git log -50 --format=%H upstream/main)" | tail -1`로 찾습니다.
4. `test.yml`의 검사를 돌립니다. 실패한 테스트는 합친 원본 커밋에서도 실패하는지 비교합니다. 사람이 쓰고 있는 Mac에서는 리눅스 컨테이너 안에서 돌립니다. macOS는 새로 만든 테스트 실행 파일마다 확인 창을 띄우고, `internal/desktopiso`의 `TestScriptFindsClaudeMoved`는 `/Applications`에 있는 Claude 앱을 실제로 켭니다.
5. `git push -u origin merge-upstream`으로 올린 뒤 `main`으로 PR을 열고 merge commit으로 머지합니다. squash나 rebase로 머지하면 다음에 원본을 합칠 때 같은 변경을 다시 합치게 됩니다.

## 릴리스

PR을 머지하거나 브랜치를 올려도 게시되지 않습니다. `v*-ko.*` 태그를 올려야 게시됩니다.

```bash
node ko/release.mjs          # Edition 테스트를 돌리고 붙일 태그를 보여 줍니다
node ko/release.mjs --push   # 같은 테스트를 돌리고 태그를 올립니다
```

도구는 `main`에 들어 있는 가장 높은 원본 버전으로 태그 이름을 정합니다. kargnas/magpie-releases는 매시 7분과 37분에 새 태그를 찾아 빌드, 서명, 게시까지 스스로 하므로, 태그를 올리면 되돌릴 틈이 거의 없습니다.

게시한 뒤 설치된 앱은 기본 설정에서 이렇게 움직입니다.

- 앱은 6시간마다 새 버전을 확인하고, 24시간에 한 번까지만 스스로 내려받습니다. 다시 시작은 사용자가 "재시작하여 업데이트"를 누를 때 하고, 누르지 않으면 앱을 종료할 때 새 버전으로 바뀝니다.
- 이미 내려받은 버전은 사용자가 직접 업데이트를 확인하지 않으면 72시간까지 그대로 둡니다. 그래서 잘못된 릴리스를 고쳐 바로 다시 게시해도, 잘못된 쪽을 먼저 받은 앱은 종료할 때 그 버전을 설치합니다. 급한 수정이면 게시된 릴리스의 설명에 `**Urgent release:**`로 시작하는 줄을 넣습니다. 릴리스 설명은 원본의 릴리스 설명을 옮겨 오므로, 원본에 이 줄이 있으면 이 저장소의 릴리스도 급한 릴리스가 됩니다.
- 설정에서 "자동 재시작"을 켠 앱은 처리 중인 요청이 없고 사용자가 창을 쓰고 있지 않을 때 스스로 다시 시작합니다.
- 다른 magpie를 Remote magpie로 쓰는 앱이 새 버전이 되면 상대에게도 업데이트를 요청합니다. 요청받은 쪽은 자동 업데이트나 자동 다운로드를 끄지 않았으면 같은 조건에서 스스로 다시 시작합니다.
- 업데이트 채널을 "안정"으로 고른 앱은 원본이 안정 버전으로 고른 버전까지만 따라갑니다. 그보다 새로운 원본으로 만든 릴리스는 받지 않습니다.
- `magpie serve`는 새 버전을 스스로 찾지 않습니다. 위의 요청을 받거나 실행 파일이 바뀌면 스스로 다시 시작합니다.
