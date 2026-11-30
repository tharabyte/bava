# 12: A model on your computer

**Goal:** the user connects a model app running on this computer, then
chats with it in the AI pane: replies stream, the model reads the Space and
changes pages it has claimed with the same tools an agent uses, each reply
ends with its summary, and chats are kept per Space. Nothing leaves this
computer.
**Specs:** `.claude/work/specs/ai-foundation.md` decisions 2 to 9, 11, 15
to 18, 23 to 31 and 34 to 40; `.ai/rules/ai.md`, `ipc.md`, `wails.md`,
`editors.md`, `design-system.md`. Mockup page "9 · AI": 9.1 setup, 9.2
settings, 9.5 chats, 9.6 drawing, 9.7 a reply arriving, 9.8 asking, 9.9 and
9.11 a selection as a chip, 9.13 attaching a folder, 9.16 summarised,
stopped and failing, 9.20 and 9.21 many attachments, 9.22 an old chat.
Design System cards AIPane, AIComposer, AIAttachMenu, AIMessage, AIStepLine,
AINote, AIError, AISummary, AIChatList, AISetup, AISettings.
**File format impact:** none in a Space. A new file of Bava's own state,
the chat transcript (`docs/file-format.md`, "Not in a file"), with a
round-trip test.
**UI impact:** the AI pane's chat (messages, step lines, notes, errors,
summary, composer with chips), the chat list, the setup view, and "Models
on this computer" in AI settings. View ▸ Ask AI About Selection.

Two parts, **12a** the model and the chat in Go and **12b** the pane and
settings, built in that order and committed by the user as one commit at
the end of the milestone.

## Constraints

- "The model decides, Bava acts. The model never touches the user's files,
  canvas or pages. It asks Bava to run a tool from a short, fixed menu
  Bava sends with every request" (2). The menu is 11's, unchanged: Look
  always, Claim, Make and Change only while "Allow the AI to edit pages" is
  on (23). Organise waits for 14.
- "Drawing ... feeds an error back at most twice behind a visible checking
  line ... Still broken after that, nothing is placed and the chat shows
  the error" (4); `.ai/rules/ai.md`, "at most two retries".
- "Asking gives the model an outline of the Space (page names, headings,
  links) and the Look tools. Bava keeps no index and no copy of pages. The
  answer names the pages it used" (6).
- "When a conversation outgrows the model ... Bava summarises the oldest
  messages and carries on, with a line 'Summarised earlier messages'. The
  full conversation stays on screen and in the transcript. Nothing is ever
  dropped silently" (11); the room comes from 39, never by asking the app
  for more (38).
- "Chats belong to the Space, with New chat ... newest first, each named
  from its first message ... The page or canvas open when a message is
  sent is attached to it ... one file of plain-text lines, one line per
  message, only ever added to:
  `<data dir>/bava/chats/<escaped Space path>/<chat id>.jsonl` ... A Space
  moved outside Bava leaves its chats detached, never deleted" (15).
- "The pane ... works with or without a page open ... what is selected on
  the page or canvas shows as a chip above the pane's message box ... ✕ on
  the chip sends without it. View ▸ Ask AI About Selection opens the pane
  with the selection attached and the cursor in the box. There are no quick
  actions. Replies stream word by word; Stop ends them. Model text is
  untrusted: no web code runs, no picture loads, links open in the
  browser" (16).
- Step lines, the checking line, what was attached, an error with Retry,
  the tokens line and the summary (17, 31). "Cost is tokens only" (14).
- Claims: "A claim ends when the AI says it is done with the page, when the
  reply or task ends (for a model Bava runs), or when the user presses
  Stop" (25); "each reply's changes are one undo step on their page" (5,
  26).
- "The user picks the kind of model app; Bava fills in its usual address
  ... Bava contacts that one address only when the user presses Connect,
  never by itself and never another address" (34).
- Attach: "this page, the selection, another page of the Space, a folder, a
  file and a picture. A picture sent to a model that cannot see pictures is
  left out of the message, and the chat says so" (35). "An attached folder
  or file is readable until Bava quits ... the chat shows the attachment as
  needing to be picked again" (36).
- "One reply runs at most 20 tool steps. At the limit the reply stops with
  a line saying so, and the summary of what was done" (37).
- "Bava talks to every model app in the common format" (38). "Room starts
  at 4,096 tokens" where the app reports nothing; "Bava summarises before a
  message would pass the room" (39).
- Libraries (40): `github.com/zendev-sh/goai` v0.11.0 (MIT), its
  OpenAI-compatible provider only, behind `internal/model`; replies with
  `markdown-it` 14.3.2 (already in Bava), `remend` 1.5.1 (Apache-2.0) and
  `dompurify` 3.5.0 (MPL-2.0 or Apache-2.0). No AI toolkit in the frontend
  (18).
- `.ai/rules/ai.md`: "no local endpoint means the feature is off"; no
  default remote URL.
- Network: a call to an address the user typed and connected is the third
  network use, after `internal/web` and the agent plug; `docs/ipc.md`
  records it. The Mac sandbox already has `network.client` (web cards);
  Flatpak already shares the network.

## How it works

- **`internal/model`** is Bava's thin layer over `goai`. `Connect(address)`
  lists the app's models (`GET <address>/v1/models`) and, for a chosen
  model, reads what the app reports: its room and whether it sees pictures.
  Ollama: `/api/ps` for the loaded model's context (`/api/show` gives the
  trained maximum, not what the app runs with) and `/api/show`'s
  `capabilities` for `vision`; LM Studio: `/api/v0/models`
  (`loaded_context_length`, `type: "vlm"`); llama.cpp: `/props`
  (`n_ctx`, `modalities.vision`). Unreported: room 4,096 and sight
  unknown. Every call goes to the connected address and nowhere else, only
  on Connect, choosing a model, and sending a message.
- **The tools are 11's.** An adapter turns each `agent.Tool` into a
  `goai.Tool` (name, description, the same JSON schema) whose `Execute`
  calls the tool's handler and returns its text, so a model and an agent
  meet the same menu, the same refusals and the same rules. A name not on
  the menu answers "not available" (2).
- **Claims have holders.** `agent.Claims` gains a holder per page: the
  agent, or one chat's reply. A reply's end releases only that reply's
  claims, and the user's Stop on a page ends whichever holds it. The agent
  and a chat never hold the same page: a claim on a held page is refused
  with who holds it.
- **A reply** (`internal/chat`) is one `goai.StreamText` call with
  `WithMaxSteps(20)`: the system text (what Bava is, the menu's rules,
  today's date, the Space's outline, the "AI rules" page if the Space has
  one), the chat so far, and the new message with what is attached. Go
  emits events to the window: `chat:text` (each piece), `chat:step` (the
  11 step-line shape), `chat:note`, `chat:error`, `chat:done` (tokens,
  stopped, step limit). Stop cancels the reply's context; Bava records
  "Stopped" itself, since the library does not report it. The reply's end
  (done, stopped, failed or the step limit) releases its claims and closes
  its summary (31), as 11's round does.
- **The checking line:** `draw_diagram` failing in a reply shows "Checking
  the diagram" on its step line; the third failure in one reply is refused
  without compiling, its answer telling the model to stop drawing, and the
  chat shows the last error (4).
- **One undo step per reply per page:** the changes a reply makes are
  applied under one undo group per page, opened at its first change and
  closed at the reply's end (`frontend/src/ai/apply.ts`); the agent keeps
  one step per tool call.
- **Transcripts** (`internal/chat/store.go`): one JSONL file per chat under
  `<data dir>/bava/chats/<escaped Space path>/`, where `<data dir>` is the
  platform data directory (Application Support, `%APPDATA%`,
  `$XDG_DATA_HOME`). Each line one record:
  `{"v":1,"kind":"user"|"reply"|"step"|"note"|"summary"|"compact","at":...,...}`;
  written as it happens, never rewritten, unknown keys kept. The chat list
  reads the first line for its name and the last for its time.
- **Long chats:** before a message is sent, Bava estimates its size from
  the tokens the app reported for the last reply plus the new text (four
  characters a token, rounded up). Past three quarters of the room, Bava
  asks the model to summarise the oldest messages, keeping the newest that
  fit in half the room, writes a `compact` record, shows "Summarised
  earlier messages", and sends the summary in place of those messages. The
  screen and the file keep everything.
- **Attachments** go with a message as records naming them. The page and
  the selection are read through the Look tools' code when sent. A page of
  the Space by its path. A folder or file comes through the system picker
  and is reachable until Bava quits: two Look tools,
  `list_attached_folder` and `read_attached_file`, see only what is
  attached to this chat, and are on the menu only while something is (3).
  A picture is read once, sent as an image part, and left out with a note
  when the app reports the model can't see. After a restart, a folder or
  file shows "Pick again".
- **Replies on screen** (`frontend/src/ai/reply.ts`): `remend` closes
  half-written formatting, `markdown-it` with raw HTML off renders, a
  picture renders as its alt text, links render plain and open in the
  browser on click, code blocks use the canvas code highlighter
  (`frontend/src/canvas/code/highlight.ts`), and `DOMPurify` cleans the
  result.

## Tasks

### Part 12a: the model and the chat

### Task 1: Connecting a model app

**Files:** `internal/model/model.go`, `internal/model/apps.go`,
`internal/model/model_test.go`, `internal/config/config.go` (`LocalApp`,
`LocalAddress`, `LocalModel`, `LocalRoom`, `LocalRoomSet`),
`internal/app/ai_model.go` (bound `ModelService`: `Connect`, `Choose`,
`SetRoom`, `Status`).
**Behavior:** decisions 34, 38, 39. The address is filled in by the app's
kind and kept as typed; nothing is called before Connect. Room is the
app's report unless the user set it; with no report, 4,096.
- [ ] Failing tests: `TestConnectListsTheModels`,
  `TestRoomFromEachApp` (stubs answering as Ollama, LM Studio and
  llama.cpp, and one answering nothing), `TestSightFromEachApp`,
  `TestNothingIsCalledBeforeConnect`, `TestOnlyTheConnectedAddressIsCalled`
  (a transport recording every host), `TestUserRoomWins`; expected
  failure: no package.
- [ ] Implement
- [ ] Green: `go test ./internal/model ./internal/config ./internal/app -run 'Connect|Room|Sight|Called|Local'`

### Task 2: The menu for a model, and claims with holders

**Files:** `internal/agent/claims.go`, `internal/agent/claims_test.go`,
`internal/chat/tools.go`, `internal/chat/tools_test.go`.
**Behavior:** decisions 2, 23, 25; "Claims have holders" above.
- [ ] Failing tests: `TestModelToolsMatchTheAgentMenu` (names, schemas,
  edit tools only while editing), `TestToolErrorReachesTheModelAsText`,
  `TestReplyEndReleasesOnlyItsClaims`, `TestHeldPageRefusedToTheOther`,
  `TestStopEndsWhicheverHolds`; expected failure: no holder, no adapter.
- [ ] Implement
- [ ] Green: `go test ./internal/agent ./internal/chat -run 'Menu|Error|Release|Held|Stop'`

### Task 3: A reply

**Files:** `internal/chat/reply.go`, `internal/chat/system.go`,
`internal/chat/reply_test.go`, `internal/app/chat.go` (bound
`ChatService`: `Send`, `Stop`, `Retry`).
**Behavior:** decisions 4, 6, 14, 17, 25, 31, 37; "A reply" and "The
checking line" above. Tests run against an `httptest` stand-in speaking the
common format, as the trial did.
- [ ] Failing tests: `TestReplyStreamsInPieces`, `TestStepsReachTheWindow`,
  `TestStopEndsTheRequestAndSaysStopped`, `TestStepLimitStopsAtTwenty`,
  `TestThirdDrawFailureIsRefused`, `TestReplyEndClosesTheSummary`,
  `TestTokensAsTheAppReports`, `TestUnreachableAppIsAnError` (Retry
  sends again), `TestSystemTextHasOutlineDateAndRules`; expected failure:
  no package.
- [ ] Implement
- [ ] Green: `go test ./internal/chat ./internal/app -run 'Reply|Step|Stop|Draw|Summary|Tokens|Unreachable|System'`

### Task 4: Chats kept per Space

**Files:** `internal/chat/store.go`, `internal/chat/store_test.go`,
`internal/app/chat.go` (`Chats`, `Open`, `New`).
**Behavior:** decision 15; "Transcripts" above.
- [ ] Failing tests: `TestTranscriptRoundTripKeepsUnknownKeys`,
  `TestLinesAreOnlyAdded`, `TestChatsNewestFirstNamedFromFirstMessage`,
  `TestSpacePathEscaped` (separators, a drive letter, unicode),
  `TestDetachedChatsAreKept`, `TestCrashCostsOnlyTheLastLine` (a cut last
  line is skipped, the rest read); expected failure: no store.
- [ ] Implement
- [ ] Green: `go test ./internal/chat -run 'Transcript|Lines|Chats|Escaped|Detached|Crash'`

### Task 5: Long chats

**Files:** `internal/chat/compact.go`, `internal/chat/compact_test.go`.
**Behavior:** decisions 11 and 39; "Long chats" above.
- [ ] Failing tests: `TestSummarisesPastThreeQuarters`,
  `TestKeepsTheNewestThatFitHalf`, `TestCompactRecordWrittenAndNoted`,
  `TestNothingSummarisedUnderTheRoom`, `TestScreenKeepsEveryMessage`
  (the open chat's records are all still read back); expected failure: no
  compaction.
- [ ] Implement
- [ ] Green: `go test ./internal/chat -run 'Summarises|Newest|Compact|Nothing|Screen'`

### Task 6: Attachments

**Files:** `internal/chat/attach.go`, `internal/chat/attach_test.go`,
`internal/agent/look.go` (the two attached-folder tools),
`internal/app/chat.go` (`PickFolder`, `PickFile`, `PickPicture`).
**Behavior:** decisions 3, 8, 35, 36; "Attachments" above. The folder tools
refuse any path outside an attached folder, `..` and links included.
- [ ] Failing tests: `TestAttachedFolderToolsSeeOnlyIt`,
  `TestFolderToolsOnlyWhileAttached`, `TestPictureLeftOutWhenTheModelCantSee`
  (with its note), `TestPictureSentWhenSightUnknown`,
  `TestAfterRestartAttachmentNeedsPicking`, `TestOpenPageAttachedWhenSent`;
  expected failure: no attachments.
- [ ] Implement
- [ ] Green: `go test ./internal/chat ./internal/agent -run 'Attach|Folder|Picture|Restart|OpenPage'`

### Part 12b: the pane and settings

### Task 7: Replies on screen

**Files:** `frontend/src/ai/reply.ts`, `frontend/src/ai/reply.test.ts`,
`frontend/package.json` (`remend`, `dompurify`).
**Behavior:** decision 16 and 40; "Replies on screen" above.
- [ ] Failing tests: `a hostile reply shows as text` (the trial's script,
  frame, picture by address, raw HTML image, `javascript:` link: no such
  element, no `src`), `half-written formatting closes while streaming`,
  `code uses Bava's highlighter`, `links carry the address to open in the
  browser`; expected failure: no module.
- [ ] Implement
- [ ] Green: `cd frontend && npx vitest run src/ai/reply.test.ts`

### Task 8: The chat in the pane

**Files:** `frontend/src/ai/chat.svelte.ts` (the chat's state from Go's
events), `frontend/src/ai/chat.test.ts`, `frontend/src/ai/AIPane.svelte`,
`frontend/src/ai/ChatMessage.svelte`, `frontend/src/ai/ChatNote.svelte`,
`frontend/src/ai/ChatError.svelte`, `frontend/src/ai/ChatList.svelte`,
`frontend/src/ai/AISetup.svelte`, `frontend/src/App.svelte`,
`frontend/src/i18n/messages.ts`; `StepLine.svelte` and `SummaryCard.svelte`
reused.
**Behavior:** decisions 15 to 17, 31, 37; boards 9.1, 9.5, 9.6, 9.7, 9.8,
9.16, 9.22. With nothing set up the pane shows the setup view. With a model
connected it shows the open chat; the agent's view from 11 moves behind the
pane's AI menu ("Your agent"), and the header reads "Your agent" while it
is shown.
- [ ] Failing tests: `pieces append to the reply`, `steps fold into one
  line`, `stopped and step-limit notes`, `an error offers Retry`,
  `the chat list is newest first`, `New chat starts empty`, `an old chat's
  folder needs picking`; expected failure: no state module.
- [ ] Implement
- [ ] Green: `cd frontend && npx vitest run src/ai/chat.test.ts`

### Task 9: The composer

**Files:** `frontend/src/ai/Composer.svelte`,
`frontend/src/ai/composer.svelte.ts`, `frontend/src/ai/composer.test.ts`,
`frontend/src/ai/AttachMenu.svelte`, `internal/app/menu/spec.json` (View ▸
Ask AI About Selection), `docs/shortcuts.md` if it gets one.
**Behavior:** decisions 16, 35; the AIComposer and AIAttachMenu cards,
boards 9.9, 9.11, 9.13, 9.20, 9.21: the selection as a chip with ✕, chips in
two rows then "+N more", names cut at 160px, the box growing to eight
lines, Enter sends, Shift+Enter breaks a line, Send turns to Stop.
- [ ] Failing tests: `the selection becomes a chip`, `✕ sends without it`,
  `chips past two rows become +N more`, `Enter sends and Shift+Enter
  breaks`, `Send is Stop while a reply arrives`, `empty cannot send`, `Ask
  AI About Selection opens the pane with the chip and the cursor`;
  expected failure: no composer.
- [ ] Implement
- [ ] Green: `cd frontend && npx vitest run src/ai/composer.test.ts`

### Task 10: Models on this computer

**Files:** `frontend/src/settings/AISection.svelte`,
`frontend/src/settings/settings.svelte.ts`,
`frontend/src/settings/settings.test.ts`.
**Behavior:** decisions 34 and 39; the AISettings card and board 9.2: App,
Address with Connect, Model, Room with its line; "Not connected", "Connected
· 3 models", and the app's own error when nothing answers.
- [ ] Failing tests: `picking an app fills its usual address`, `Other
  starts empty`, `nothing is called until Connect`, `Room says where it
  came from`, `a typed room is kept`; expected failure: no section.
- [ ] Implement
- [ ] Green: `cd frontend && npx vitest run src/settings/settings.test.ts`

### Task 11: Pictures and a walk

**Files:** `frontend/tests/visual/ai.spec.ts` (new pictures: the pane
with a reply, steps, notes and summary; the composer with chips; the chat
list; the setup view; the settings section), `tests/e2e/chat/`,
`internal/e2e/` (a stand-in model app the walk starts),
`.github/workflows/` only if the walk list is declared there.
**Behavior:** the exit: "tests against a local stub, never a live
endpoint". The `chat` walk connects the stand-in in AI settings, asks for a
diagram on a page, sees the steps and the summary, presses ⌘Z, and reopens
the chat after a relaunch. It runs on all three systems and in each store's
package.
- [ ] Failing test: the walk, before Tasks 1 to 10 exist; expected failure:
  no Models on this computer.
- [ ] Implement
- [ ] Green: `cd frontend && npm run browser`, then the CI matrix

### Task 12: Docs and records

**Files:** `docs/ipc.md` (`ModelService`, `ChatService`, the `chat:*`
events, the third network use), `docs/file-format.md` ("Not in a file":
the transcript lines), `.ai/rules/ai.md` (the common format, the room, the
holders), `docs/decisions.md` (a dated row per decision 34 to 40),
`docs/release-checklist.md` (a real Ollama and LM Studio at a window on
each system; a model that sees pictures and one that doesn't),
`.claude/plan/roadmap.md` (12's line for 34 and 38),
`.claude/skills/build-step/SKILL.md` (repo state), `NOTICE` if a new
library's licence asks for it.
- [ ] Implement
- [ ] Green: every gate below

## Artifacts

- IPC: `docs/ipc.md`. Bava's own state: `docs/file-format.md` with the
  round-trip test of Task 4.
- New components: `.ai/rules/design-system.md` inventory (AIPane, Composer,
  AttachMenu, ChatMessage, ChatNote, ChatError, ChatList, AISetup).
- New strings: `frontend/src/i18n/messages.ts`.
- New menu item: `docs/shortcuts.md` if it gets a shortcut.
- Gates: `go vet ./internal/... .`, `go test ./internal/... .`,
  `npm run check`, `npm run lint`, `npm test`, `npm run build`,
  `npm run browser`; CI end-to-end.

## Out of scope

Online models, keys and consent (13); Organise, tasks of several steps and
their own limit (14); asking a model app for more room (38); looking for a
model app by itself (34); a lasting permission for attached folders (36);
a chat's files moving with a Space renamed inside Bava, and "relink
history" for a detached one; a picture made by the model.

## As built

Built 2026-11-30, in the order of the tasks, with the trials and the design
changes first (decisions 34 to 40; Design System version 21, mockup boards
9.2 and 9.22).

- **12a.** `internal/model` (connect, models, room and sight per app, the
  chat model in the common format through `goai` v0.11.0);
  `internal/chat` (the menu adapter, the reply with its 20-step limit, Stop,
  the checking line and the two-retry limit on drawing, transcripts, long
  chats, attachments, Retry); `ModelService` and `ChatService`; claims with
  holders. Turning agents off, or the last agent going, now releases only the
  agent's claims; turning edits off releases all.
- **12b.** `ai/reply.ts`; the pane (`AIPane`, `ChatMessage`, `ChatNote`,
  `ChatError`, `ChatList`, `AISetup`, `ChatComposer`) over `chat.svelte.ts`,
  `chat-pane.svelte.ts` and `composer.svelte.ts`; "Models on this
  computer" over `settings/local-model.svelte.ts`; View ▸ Ask AI About
  Selection; a reply's changes to the open page join into one undo step
  (`history.mutate(..., join)`, and the editor's history told the change
  follows the one before). Your agent keeps one step per tool call.
- **Tests.** Go: `internal/model`, `internal/chat` (against a stand-in model
  app speaking the common format), `internal/app` chat and model services,
  claims with holders, the walk's stand-in. Frontend: reply, chat, chat
  pane, composer, chat list, local model, history join, apply join, the
  driver's `model` step. Pictures: `testdata/visual/ai/chat--*` and
  `settings/ai--local-*`, the agent's pictures redrawn under the pane's
  header. Walk: `chat` on all three systems and in each store's package.

**Deviations.**
- The outline the model reads first lists the Space's pages and folders, not
  their headings and links (decision 6): Go holds no Markdown reader
  (decision 33), and reading every page through the page worker before each
  message would be slow on a large Space. The model reads pages with its
  tools.
- A reply's summary is shown when it ends but is not kept in the chat's file,
  so a reopened chat shows its steps, notes and tokens without it.
- The component plan named `Composer.svelte`; it is `ChatComposer.svelte`,
  as a file named only by case apart from `composer.svelte.ts` breaks the
  type checker on macOS.
- With nothing set up and agents off, the pane shows the three ways in, as
  drawn; the agent's view shows while agents are allowed or the plug is on.

**After review.** Bava never follows a model app's redirect, so nothing at
the connected address can send it elsewhere; chats refuse to start when the
data folder cannot be found; the chat's refusals reach the window as codes
it words (`notSetUp`, `noSpace`, `noChatsFolder`, `busy`, `pickAgain:`);
a failed reply carries the system's cause, framed in Bava's words; the new
controls have focus rings and a reply's links are reached with Tab and
opened with Enter; the AI pane's keys are in `docs/shortcuts.md`; a Connect
answered after the app or address changed is dropped; `goai` is a direct
requirement.

Owed at a running window: `docs/release-checklist.md`, "A model on this
computer".

