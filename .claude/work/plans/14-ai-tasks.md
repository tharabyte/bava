# 14: Tasks of several steps

**Goal:** a reply can carry a long job on past 20 steps when the user
presses Continue, and the AI can organise the Space (make a folder, rename
or move a page or folder, move one to Trash) with Bava's own link repair;
the summary lists all of it, and ⌘Z in the Files tree takes back its
renames and moves.
**Specs:** `.claude/work/specs/ai-foundation.md` decisions 3, 20, 23 to
27, 30, 31, 37, 45 and 46; `.ai/rules/ai.md`, `ipc.md`, `editors.md`
(⌘Z routing). Mockup page "9 · AI": 9.14 a task under way, 9.15 the end of
a task, 9.24 paused at 20 steps. Design System cards AINote, AISummary
(version 25).
**File format impact:** none. Organising writes what the user's own
rename, move and Trash write.
**UI impact:** Continue under "Stopped at 20 steps"; Renamed, Moved and
Moved to Trash in the summary; ⌘Z in the Files tree for the AI's renames
and moves.

## Constraints

- "A reply stops at 20 steps ... with 'Stopped at 20 steps' and a Continue
  button that allows 20 more, as often as the user presses it. While it
  waits, the pages it holds stay held; Stop, or sending another message,
  ends it and gives them back. The summary comes when the reply ends,
  covering every step" (45).
- "The AI may create pages and folders, rename and move them, and move them
  to Trash. A rename or move repairs every link to the page as it does for
  the user: that is Bava's link repair, not an AI edit, and pages being
  edited or locked are skipped and named. The AI never empties Trash and
  never deletes anything for good" (30).
- "With 'Allow the AI to edit pages' off ... Claim, Make, Change and
  Organise are not on its menu" (23). "Organise ... comes with tasks of
  several steps in Milestone 14" (20): the user's agent gets the same
  tools.
- "Locks are the user's. A locked page refuses every AI change, rename,
  move and trash" (27).
- "⌘Z in the Files tree takes back the AI's renames and moves ... kept for
  this in memory until Bava quits. The summary lists each one, old name to
  new. A page created and one moved to Trash stay as decision 26 says"
  (46).
- The summary's groups, in order: Created, Changed, Renamed, Moved, Moved
  to Trash, Skipped, Other pages (31; the AISummary card).

## How it works

- **The organise tools** (`internal/agent/organise.go`): `create_folder`,
  `rename`, `move`, `move_to_trash`, on the edit menu only. Go checks the
  path against the Space and refuses a page another holder edits, then asks
  the window (`agent:ask` kind `organise`), which runs the same code as the
  Files tree: its rename, move and Trash with link repair. The window
  refuses a locked page, or a folder holding one, and answers what it did:
  the new path, links repaired, pages skipped and why, links now missing.
  Nothing moves files by another route.
- **A page the AI holds** may be renamed or moved by it; its claim follows
  the new path. A page the user has open moves as when the user moves it.
- **Continue** (`internal/chat`): a reply that reached 20 steps ends its
  stream but not its claims; the chat is "paused". `ChatService.Continue`
  sends the conversation as it stands, the last tool answers included, for
  20 more steps. Stop on a paused chat, or a new message in it, gives its
  pages back and ends it. The window keeps the reply's summary open across
  a pause and shows it when the reply ends.
- **The summary** gains rows from the organise answers: Renamed and Moved
  (old name to new, links repaired), Moved to Trash, Skipped (locked, held
  by the user's agent or a chat), Other pages (links now missing).
- **⌘Z in the Files tree** (`frontend/src/files/ai-moves.svelte.ts`):
  each AI rename or move is pushed (from, to) as the window applies it;
  with the tree focused, ⌘Z pops the last and moves it back through the
  same rename or move, links repaired back. Kept in memory until Bava
  quits. The user's own renames and moves are not on it.

## Tasks

### Task 1: The organise tools

**Files:** `internal/agent/organise.go`, `internal/agent/organise_test.go`,
`internal/agent/tools.go` (on the edit menu), `internal/agent/claims.go`
(a claim follows a rename or move).
**Behavior:** decisions 20, 23, 27, 30.
- [ ] Failing tests: `TestOrganiseToolsOnlyWhileEditing`,
  `TestRenameAsksTheWindowAndAnswersWhatItDid`,
  `TestOrganiseRefusesWhatTheSpaceRefuses` (outside the Space, hidden,
  missing), `TestOrganiseRefusesAPageAnotherHolds`,
  `TestLockedIsRefusedByTheWindow`, `TestClaimFollowsARename`,
  `TestNoToolEmptiesTrash` (the menu holds no such tool); expected
  failure: no tools.
- [ ] Implement
- [ ] Green: `go test ./internal/agent -run 'Organise|Rename|Locked|Claim|Trash'`

### Task 2: Organising in the window

**Files:** `frontend/src/ai/organise.ts`, `frontend/src/ai/organise.test.ts`,
`frontend/src/ai/page-answers.ts` (the `organise` answer),
`frontend/src/App.svelte` (the Files tree's own rename, move, Trash and
new folder, with their link repair).
**Behavior:** decision 30: locked pages and folders holding one refused;
the answer lists the new path, links repaired, skipped, missing.
- [ ] Failing tests: `a rename answers its new path and the links
  repaired`, `a locked page is refused`, `a folder holding a locked page is
  refused`, `move to Trash answers restorable`, `a missing link is named`;
  expected failure: no module.
- [ ] Implement
- [ ] Green: `cd frontend && npx vitest run src/ai/organise.test.ts src/ai/page-answers.test.ts`

### Task 3: Continue

**Files:** `internal/chat/reply.go`, `internal/chat/conversation.go`,
`internal/chat/continue_test.go`, `internal/app/chat.go` (`Continue`,
Stop and Send ending a paused reply), `internal/app/chat_test.go`,
`frontend/src/ai/chat.svelte.ts`, `frontend/src/ai/chat-pane.svelte.ts`,
`frontend/src/ai/ChatNote.svelte` (Continue under the note),
`frontend/src/ai/AIPane.svelte`.
**Behavior:** decision 45; board 9.24.
- [ ] Failing tests: `TestStepLimitKeepsTheClaims`,
  `TestContinueCarriesOnFromTheLastStep` (the stand-in sees the last tool
  answers and no new user message), `TestStopEndsAPausedReply`,
  `TestNewMessageEndsAPausedReply`; window: `the step limit offers
  Continue`, `Continue sends`, `the summary waits for the reply's end`;
  expected failure: claims released at the limit, no Continue.
- [ ] Implement
- [ ] Green: `go test ./internal/chat ./internal/app -run 'StepLimit|Continue|Paused'` and `cd frontend && npx vitest run src/ai/chat.test.ts src/ai/chat-pane.test.ts`

### Task 4: The summary and ⌘Z in Files

**Files:** `frontend/src/ai/summary.svelte.ts`, `frontend/src/ai/summary.test.ts`,
`frontend/src/ai/SummaryCard.svelte`, `frontend/src/files/ai-moves.svelte.ts`,
`frontend/src/files/ai-moves.test.ts`, `frontend/src/shell/edit-target.ts`,
`frontend/src/App.svelte`, `frontend/src/i18n/messages.ts`.
**Behavior:** decisions 31 and 46; boards 9.15.
- [ ] Failing tests: `the summary lists renames and moves, old to new`,
  `moved to Trash and skipped`, `⌘Z in Files takes back the last AI move`,
  `again for the one before`, `the user's own moves are not on it`,
  `⌘Z routes to Files when the tree has focus`; expected failure: no rows,
  no undo.
- [ ] Implement
- [ ] Green: `cd frontend && npx vitest run src/ai/summary.test.ts src/files/ai-moves.test.ts src/shell`

### Task 5: Pictures, the walk and docs

**Files:** `frontend/tests/visual/chat.spec.ts` (paused with Continue; the
summary with renames, moves and Trash), `tests/e2e/agent.json` (the agent
makes a folder and moves a page into it; the tree shows it; a link to it
still works), `docs/ipc.md` (the `organise` question, `Continue`),
`docs/testing.md`, `docs/decisions.md`, `docs/release-checklist.md`,
`docs/shortcuts.md` (⌘Z in Files), `.ai/rules/ai.md`,
`.claude/skills/build-step/SKILL.md`.
- [ ] Implement
- [ ] Green: every gate, `npm run browser`, then the CI matrix

## Artifacts

- IPC: `docs/ipc.md`. Shortcuts: `docs/shortcuts.md`. New strings:
  `frontend/src/i18n/messages.ts`.
- Owed at a running window: `docs/release-checklist.md`, a long job past
  20 steps with Continue; "tidy this Space" with a locked page in it; ⌘Z in
  Files taking back a move with its links.
- Gates: `go vet ./internal/... .`, `go test ./internal/... .`,
  `npm run check`, `npm run lint`, `npm test`, `npm run build`,
  `npm run browser`; CI end-to-end.

## Out of scope

Emptying Trash or deleting for good (never); undo for the user's own
renames and moves; Continue after Bava quits (claims end with it);
organising across Spaces.

## As built

All five tasks built test first. Gates on the host: go vet 0, e2e vet 0,
go test 0 (20 packages), check 0, lint 0, `npm test` 0 (3,487 passed),
build 0; `npm run browser` 0 (646 passed), four new references read in both
themes (`ai/chat--paused`, `ai/agent--tidy`). The CI walks are not run yet.

Deviations from the plan:
- The agent walk checks the move on disk and ⌘Z in Files moving it back;
  it does not follow a link. Link repair after a move is the Files tree's
  own, tested already; the window's organise answer counts what it did.
- Undo in the Files tree goes there only with an AI move to take back; every
  other command, and Undo with none, goes where it went before (the browser
  suite caught Select All and Paste going nowhere).
- An organise waits 2 minutes for the window, not 10 seconds: its link
  repair reads and writes every page linking to what moved.
- Continue summarises first, as Send does. A long job is one message and its
  replies, so when no whole turn fits the job itself is summarised and the
  model is told to carry on from the summary (`carryOn`).
- A page another AI holds, or that the user stopped, is refused in Go, which
  tells the window (`organise` `skipped`) so the summary lists it under
  Skipped with why.

Review (spec-reviewer) found six blockers, all fixed with a test each:
Stop on a paused reply holding nothing now ends it; leaving a paused chat
(another chat, a new chat, another Space) ends it and gives its pages
back; a refused Continue keeps it paused; ⌘Z in Files forgets the last
Space's moves and any the user's own rename, move or Trash touches; a page
the user stopped cannot be organised, and stays stopped under a new name;
the lock check refuses when the Space cannot be read, and organising runs
in turn with every rename, move and Trash. Also fixed: Continue refused
unless the last reply paused; ⌘Z takes back by identity, and a failed
take-back leaves the list; the summary's arrow is a message.

Owed at a running window: `docs/release-checklist.md` "Tasks of several
steps".
