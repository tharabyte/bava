# 13: Online models with your key

**Goal:** the user adds online models with their own key, after agreeing
once to send their work to the services they set up; the key lives only in
the system's password safe; the message box picks which model answers; each
reply names its model and its tokens; errors say what to do. Bava sends
nothing anywhere the user did not set up.
**Specs:** `.claude/work/specs/ai-foundation.md` decisions 12 to 14, 38,
39 and 41 to 44; `.ai/rules/ai.md`, `ipc.md`, `wails.md`,
`design-system.md`. Mockup page "9 · AI": 9.2 settings with online models,
9.3 adding one, 9.23 choosing which model answers. Design System cards
AISettings, AIComposer, AIMessage (version 23).
**File format impact:** none in a Space. Settings gain the online models
(no keys) and the consent; the chat's reply line gains the model's name
(`docs/file-format.md`, "Not in a file"), round-trip tested.
**UI impact:** "Online models" in AI settings (the list, Add, Remove,
Withdraw consent, the add form with Service, Check key and the consent
statement); the model list in the message box; the model's name on each
reply's tokens line; worded errors.

## Constraints

- "Keys go to the system's safe: the Keychain on macOS, Credential Manager
  on Windows ... On Flathub, the Secret portal gives Bava a lock of its own
  ... a small file encrypted with it ... never a plain file" (12).
  `internal/secrets` (built in 11) is the only place a key is written.
  Linux outside Flatpak has no safe: as the agent's code there, a key then
  lasts until Bava quits, and AI settings say so.
- "Consent is one general statement in AI settings, shown once before the
  first online model is added, with an unticked box. No company is named in
  it, and nothing is asked per message ... You can withdraw at any time in
  AI settings. Bava then stops sending and deletes your keys from this
  computer" (13), wording verbatim from the spec. "A model on the user's
  computer needs no consent."
- "Cost is tokens only: each reply shows what was sent and received, as the
  service reports it. No prices" (14).
- Services (41): OpenAI, Anthropic, Google, OpenRouter, Mistral, xAI,
  DeepSeek, Other; the usual address filled in and editable; the common
  format for all but Anthropic, which gets its own.
- "Several models, picked in the message box ... the one picked answers
  from then on, and each reply notes which model wrote it" (42).
- Room 128,000 unless the service reports it (OpenRouter); pictures sent
  unless the service says the model can't see (43).
- Errors name what to do; "The key never appears in an error, a log or a
  chat file" (44).
- `.ai/rules/ai.md`: "No proxy, relay, default remote URL or hosted
  fallback". A service's usual address is filled in only when the user
  picks that service; nothing is called before Check key or a message.
- Exit (roadmap): "no credential in any plain file Bava writes; every
  endpoint from user settings".

## How it works

- **`internal/model/services.go`:** the list, each a name, its usual
  address as a full base (`https://api.openai.com/v1`,
  `https://api.anthropic.com/v1`,
  `https://generativelanguage.googleapis.com/v1beta/openai`,
  `https://openrouter.ai/api/v1`, `https://api.mistral.ai/v1`,
  `https://api.x.ai/v1`, `https://api.deepseek.com/v1`; Other empty) and
  its format (`common` or `anthropic`). An online address is used as it is,
  with `/models` and `/chat/completions` (or Anthropic's `/messages`) after
  it; a local app's keeps 12's handling.
- **Check key** (`model.CheckKey(service, address, key)`): lists the
  models the key can use (`GET <address>/models`, `Authorization: Bearer`,
  or Anthropic's `x-api-key` and `anthropic-version`), and reads the room
  where the service reports it. The same client as 12, which never follows
  a redirect.
- **The chat model** comes from the active model: the local one (12), or
  an online one built with `goai`'s compatible provider and the key, or its
  Anthropic provider. The key is read from the safe for each message,
  never kept in settings, a log or a chat file.
- **Settings** (`internal/config`): `OnlineModels` as
  `[{id, name, service, address, model, room, roomSet}]`, `AIConsent`
  (`{agreed, at}`), and `ActiveModel` (`local` or an online model's id).
  A key's name in the safe is `online:<id>`. Adding goes through Go
  (`ModelService.AddOnline`), which writes the key to the safe before the
  window saves the model; Remove deletes the key; Withdraw deletes every
  key, clears the online models and the consent, and falls back to the
  local model.
- **Errors** become codes the window words (`badKey`, `quota`,
  `rateLimit`, `unreachable`, `modelGone`, `refusedPicture`) from the
  service's status and error body; anything else is the cause as the
  system gave it. Every error text passes through a scrub that replaces the
  key, if it appears, before it leaves Go.
- **The model's name** goes on each reply: `Done.Model`, kept in the chat's
  reply line, shown on the tokens line.

## Tasks

### Task 1: Services, Check key and the chat model

**Files:** `internal/model/services.go`, `internal/model/online.go`,
`internal/model/online_test.go`.
**Behavior:** decisions 41, 43; "How it works" above.
- [ ] Failing tests: `TestServicesAndTheirAddresses`,
  `TestCheckKeyListsModelsInEachFormat` (stand-ins speaking the common
  format with a bearer key and Anthropic's with `x-api-key`),
  `TestRoomFromOpenRouterElse128k`, `TestOnlineChatSendsTheKeyOnlyToItsAddress`
  (a transport recording host and headers), `TestAnthropicChatStreams`,
  `TestNoRedirectWithAKey`; expected failure: no services.
- [ ] Implement
- [ ] Green: `go test ./internal/model`

### Task 2: Keys, consent and the active model

**Files:** `internal/config/config.go`, `internal/config/config_test.go`,
`internal/config/json_test.go`, `internal/app/ai_model.go`
(`ModelService.AddOnline`, `RemoveOnline`, `Withdraw`, `CheckKey`),
`internal/app/ai_model_test.go`, `main.go`.
**Behavior:** decisions 12, 13, 42.
- [ ] Failing tests: `TestOnlineModelsRoundTripWithoutKeys`,
  `TestAddOnlineNeedsConsent`, `TestKeyGoesToTheSafeOnly` (after adding,
  every file under the config and data folders is read and holds no key),
  `TestRemoveDeletesItsKey`, `TestWithdrawDeletesEveryKeyAndFallsBack`,
  `TestNoSafeKeepsTheKeyUntilQuit`; expected failure: no fields, no methods.
- [ ] Implement
- [ ] Green: `go test ./internal/config ./internal/app -run 'Online|Consent|Key|Withdraw|Safe'`

### Task 3: Replies from an online model

**Files:** `internal/chat/reply.go`, `internal/chat/errors.go`,
`internal/chat/errors_test.go`, `internal/chat/reply_test.go`,
`internal/app/chat.go`, `internal/app/chat_test.go`.
**Behavior:** decisions 14, 42 to 44.
- [ ] Failing tests: `TestReplyNamesItsModel`, `TestErrorsAsCodes`
  (401, 403, 402, 429 with and without a quota message, 404 model,
  unreachable, a picture refused), `TestKeyNeverInAnError` (a stand-in that
  echoes the key back in its error body), `TestOnlineNeedsConsentAndKey`,
  `TestActiveModelAnswers`; expected failure: no model on `Done`, raw errors.
- [ ] Implement
- [ ] Green: `go test ./internal/chat ./internal/app -run 'Model|Error|Key|Consent|Active'`

### Task 4: Online models in AI settings

**Files:** `frontend/src/settings/online-models.svelte.ts`,
`frontend/src/settings/online-models.test.ts`,
`frontend/src/settings/AISection.svelte`,
`frontend/src/settings/settings.svelte.ts`, `frontend/src/i18n/messages.ts`.
**Behavior:** decisions 13, 41; boards 9.2 and 9.3: the list with Remove,
Add online model, Withdraw consent (asked once more with a ConfirmDialog),
the form (Service fills Address, Key as a password field, Check key, Model,
Name in Bava, the consent statement the first time, Add model disabled
until ticked).
- [ ] Failing tests: `picking a service fills its address`, `Other starts
  empty`, `nothing is called before Check key`, `Add needs the box ticked
  the first time only`, `the key never reaches the settings store`,
  `Withdraw clears the models and the consent`; expected failure: no module.
- [ ] Implement
- [ ] Green: `cd frontend && npx vitest run src/settings/online-models.test.ts`

### Task 5: Which model answers

**Files:** `frontend/src/ai/ChatComposer.svelte`,
`frontend/src/ai/model-list.ts`, `frontend/src/ai/model-list.test.ts`,
`frontend/src/ai/chat.svelte.ts`, `frontend/src/ai/AIPane.svelte`,
`frontend/src/App.svelte`.
**Behavior:** decision 42; board 9.23 and the AIComposer card: the
model's name opens the list (this computer, then online models by name with
their model in mono, a tick, AI settings); picking one sets the active
model; the tokens line names the model; errors worded by code.
- [ ] Failing tests: `the list holds the local model then the online ones`,
  `picking makes it the active model`, `the tokens line names the model`,
  `each error code has words`; expected failure: no list.
- [ ] Implement
- [ ] Green: `cd frontend && npx vitest run src/ai/model-list.test.ts src/ai/chat.test.ts`

### Task 6: Pictures, a walk and docs

**Files:** `frontend/tests/visual/chat.spec.ts` (settings with online
models, the add form, the model list), `tests/e2e/online.json`,
`internal/e2e/model.go` (the stand-in also answers as an online service,
requiring the walk's key), `.github/workflows/ci.yml` (the walk added),
`docs/ipc.md`, `docs/file-format.md`, `docs/testing.md`,
`docs/decisions.md`, `docs/release-checklist.md`, `.ai/rules/ai.md`,
`.claude/skills/build-step/SKILL.md`.
**Behavior:** the exit. The `online` walk ticks the consent, adds an
online model at the stand-in (Other, a made-up key), checks the key, asks a
question, sees the reply and the model's name, then reads
`settings.json` back and finds no key in it. On all three systems and in
each store's package, so the key goes through each system's real safe.
- [ ] Failing test: the walk, before Tasks 1 to 5; expected failure: no
  Online models section.
- [ ] Implement
- [ ] Green: `npm run browser`, then the CI matrix

## Artifacts

- IPC: `docs/ipc.md` (the new `ModelService` methods, the error codes).
- Bava's own state: `docs/file-format.md` (settings' online models and
  consent; the reply line's model), with round-trip tests.
- New strings: `frontend/src/i18n/messages.ts`.
- Owed at a running window: `docs/release-checklist.md`, a real key with
  each of OpenAI, Anthropic and Google on each system; Withdraw leaves no
  entry in the Keychain, Credential Manager or the sealed file.
- Gates: `go vet ./internal/... .`, `go test ./internal/... .`,
  `npm run check`, `npm run lint`, `npm test`, `npm run build`,
  `npm run browser`; CI end-to-end.

## Out of scope

Tasks of several steps and Organise (14); company cloud accounts (Azure
OpenAI, Amazon Bedrock, Google Vertex); prices; a service's own extras
(web search, code running); the public privacy policy and its review
(16); trying a real hosted model in CI (keys are the user's).

## As built

Built 2026-12-01, the designs first (Design System version 23, mockup
boards 9.2, 9.3 and 9.23).

- **Go.** `internal/model/online.go`: the services, Check key in both
  formats, the online chat model (`compat` with the key, or `anthropic` with
  the environment ignored), error codes from the status and body, and
  `Scrub`. `internal/app/keys.go`: keys in the password safe as
  `online:<id>`, in memory where there is none. `ModelService`: `Services`,
  `CheckKey`, `AddOnline` (refused before consent), `RemoveOnline`,
  `Withdraw`. Settings: `onlineModels`, `aiConsent`, `aiConsentAt`,
  `activeModel`, an active model that is gone falling back to `local`.
  Chats send to the active model, refused without consent (`noConsent`) or
  its key (`noKey`); each reply's `done` names its model and its error code.
- **Window.** `settings/online-models.svelte.ts` and the section in
  `AISection.svelte`; Withdraw asks first through the window's confirm;
  `ai/model-list.ts` and the model's name in the message box opening the
  list (menus gained headings, a hint in mono and a tick); errors worded by
  code; the tokens line names the model.
- **Tests.** Go: services, Check key in both formats against stand-ins, the
  key sent only to its address and never on a redirect, the environment
  ignored, errors as codes, a key echoed back by a service scrubbed, no key
  in any file under the config and data folders, Remove and Withdraw, no
  safe. Frontend: online models, model list, worded errors, the driver's
  `nokey` step. Pictures: `settings/ai--online-add-*`,
  `settings/ai--online-list-*`, `ai/chat--models-*`. Walk: `online`.

**Deviations.**
- Withdraw asks through the window's own confirmation rather than the
  ConfirmDialog component directly; it is the same dialog.
- The first service picked fills Name in Bava with the service's name when
  it is empty; the user can change it.
- Menus' items gained an optional hint and tick, and a heading kind, for the
  model list; the canvas menus do not use them. The heading is drawn, not
  announced as a group to screen readers (Ark's item groups would need the
  menu split into groups); left for later.
- An online model's room cannot be changed in AI settings yet: it is the
  service's figure, or 128,000 (decision 43 says the user can change it);
  left for later.
- After review: a key the password safe would not delete stops Remove and
  Withdraw and says why; an agreement given while adding a model that then
  failed is taken back; the `nokey` walk also searches Bava's log folder;
  the hint says "never in a plain file", true on Flathub's sealed file too.

Owed at a running window: `docs/release-checklist.md`, "Online models with
your key".

