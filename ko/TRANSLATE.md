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
6. Terminology: look a term up in `ko/dict/i18n.json` and `ko/dict/plugins/*.json` before translating it, and reuse what is there. Established terms: provider/vendor → 공급자, quota → 사용 한도, gateway → 게이트웨이, agent → 에이전트, account → 계정, subscription → 구독, plan → 구독 플랜 (요금제 for pricing tiers), routing group → 라우팅 그룹, check-in → 출석 체크, key → 키, relay → 릴레이, fallback → 대체 경로, context window → 컨텍스트 창, usage window → 사용량 집계 기간, spend cap → 지출 한도, request → 요청, session → 세션, sub-agent → 하위 에이전트, member → 구성원.
7. Translate meaning, not word order: natural Korean a Korean developer expects in a desktop app.
