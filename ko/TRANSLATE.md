# Translating magpie into Korean

This guide is for whoever translates the strings `node ko/i18n.mjs missing` lists: a person, or an LLM the sync scheduler runs.

## Input and output

`node ko/i18n.mjs missing ko-missing.json` writes a JSON array of `{file, en, zh, ja}`. `en` is the English UI string and the dictionary key. `zh` and `ja` are the app's Chinese and Japanese translations; use them only to understand meaning and UI context.

Write a JSON object that maps every `en`, exactly as given, to its Korean translation, then run `node ko/i18n.mjs merge <that file>`. `merge` refuses any entry whose key the app doesn't have or whose `{placeholders}` and tags differ from the English, and lists them.

## Rules

1. Keep every `{placeholder}` and every HTML tag (`<b>`, `</b>`, `<a href="...">`, `<code>`) exactly as in `en`. Move them to where Korean grammar needs them.
2. A particle after a `{placeholder}` cannot see its last syllable. Prefer constructions without 이/가, 을/를, 은/는, (으)로 right after one ("{name} 항목을", "{agent}에서", "출처: {agent}"). Write "(으)로" or "이(가)" only when nothing natural avoids it.
3. Keep unchanged: `magpie` (always lowercase); product, company, model and vendor names (Claude Code, Codex, ChatGPT, Gemini CLI, OpenRouter, Kimi, DeepSeek); commands, flags, file names, paths, environment variable names, URLs, keyboard shortcuts and code (`-p`, `/fast`, `config.toml`).
4. Keep symbols such as `↗`, `…`, `›`, `·`, `→`, `—`, and emoji where the English has them.
5. Tone:
   - Full sentences use the formal polite style: "~합니다", "~했습니다", "~하세요", "~할까요?".
   - Buttons, menu items, labels, column heads and short fragments are noun phrases without a final period: "다시 시작", "계정 그룹", "{q} 계산하기".
   - No final period where the English has none; a full English sentence with a period ends with one.
6. Terminology: look a term up in `ko/dict/i18n.json` and `ko/dict/plugins/*.json` before translating it, and reuse what is there. A string that names another string's label (a page, a tab, a button, a setting, "Settings › Privacy") uses that label's Korean exactly. Established terms:
   - provider → 공급자; vendor (the company that runs a service) → 업체; account → 계정; subscription → 구독; plan → 요금제 (product names such as Token Plan stay); key → 키; gateway → 게이트웨이; agent → 에이전트; subagent → 서브에이전트; the lead (the main agent) → 메인 에이전트.
   - request → 요청 (요청 {n}건); call → 호출 (호출 {n}회); turn → 턴 ("{n} turns" → "{n}턴", "turn {n}" → "{n}번째 턴"); session → 세션; conversation → 대화.
   - routing group → 라우팅 그룹; member → 멤버; fallback → 대체 (대체 모델, 대체 공급자); classifier → 분류기; decision model → 판단 모델; rule → 규칙.
   - quota, allowance → 한도 ("Quotas" → 사용 한도); cap, a ceiling the user sets → 상한 (spend cap → 지출 상한); usage window → as an allowance "5시간 한도", "주간 한도", as a span of time 기간 or 사용 기간; reset → 초기화 (a reset a user owns and spends → 초기화권); rest, resting → 휴식, 휴식 중; pause → 일시 중지; pace → 사용 속도; a point in time → 시각, a duration → 시간.
   - check-in → 출석 체크; credit → 크레딧; balance → 잔액; pay-as-you-go → 종량제; relay → 중계 서비스; tier → 티어 (service tier), 등급 (a model family's tier).
   - context window → 컨텍스트 윈도우; reasoning → 추론; effort → 추론 강도; thinking → 사고; Fast, Ultrafast → 고속, 초고속.
   - sign in, sign out → 로그인, 로그아웃; secret → 시크릿; mask, redact → 마스킹; way out to the internet → 인터넷 출구.
   - Library → 라이브러리; skill → 스킬; hook → 훅; instructions → 지침; memory → 메모리; give to an agent, take away → 적용, 해제; built-in → 내장; move a subscription onto its plugin → 플러그인으로 이전; front matter → 프론트매터; repository → 저장소.
   - Enable, Disable as buttons → 사용 설정, 사용 중지; On, Off → 켜짐, 꺼짐; deprecated, retired → 지원 중단 예정, 지원 종료.
   - Pages: Agents 에이전트, Sessions 세션, Library 라이브러리, Artifacts (kept), Providers 공급자, Routing 라우팅, Routing groups 라우팅 그룹, Gateway 게이트웨이, Usage 사용량, Masking 마스킹, Plugins 플러그인, Settings 설정. Tabs: General 일반, Models 모델, Privacy 개인정보 보호, Network and sharing 네트워크 및 공유, Advanced 고급, Appearance 모양, Built-in 내장.
   - Another product's own menu path with no Korean UI (GitHub's "Settings › Developer settings › OAuth Apps") stays in English.
7. Translate meaning, not word order: natural Korean a Korean developer expects in a desktop app.
