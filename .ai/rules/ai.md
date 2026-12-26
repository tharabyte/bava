# AI

Rules for AI features.

## No service of ours
Calls go from the user's machine to an endpoint they chose, with their
credentials. No proxy, relay, default remote URL or hosted fallback: no local
endpoint means the feature is off.

## Credentials live in the OS secret store
Keychain, Credential Manager, and on Linux the desktop's password store, over
the Secret Service interface (`internal/secrets/secrets_linux.go`). That store
holds every program's passwords: search only for bava's own entries, by
service and name, and read nothing else. No store, or one the user leaves
locked: a new key lasts until bava quits, and one already in it is said to be
locked, never gone. Never a plain file, config file, transcript, log or error
message.

## Model output is compiled before the user sees it
Generated D2 is compiled in-process; on a diagnostic the error is fed back,
**at most two retries**, with a visible checking state (each hosted retry costs
the user money). Never skip it to show what came back. A diagram still broken
is not placed; a D2 code block still broken goes in as written, its error
named in the chat. Equations are checked the same way.

## AI edits are transactions, with no review
An edit enters as a ProseMirror transaction, CodeMirror change or
`history.mutate`, so the page's undo history holds it: a reply's changes are
one ⌘Z step. It lands at once; there are no proposals, drafts or review list.
A page the AI changed keeps its state from before the first change in memory
until bava quits, so ⌘Z works on it later too.

## No second pipeline
The AI writes D2 source, which goes through the existing `Render` path,
debounce and goldens.

## Consent is one general statement
In AI settings, before the first online model, with an unticked box; no
company named, nothing asked per message. Nothing reaches an online service
before the box is ticked or consent was given, not even a key to check: Go
refuses `CheckKey` without it.

## A reply reads settings as it goes
Editing, online models and consent are read at each tool call and model
turn, never once at the start. Editing turned off: the edit tools refuse and
the chats' claims are given back; the reply carries on reading. Consent
withdrawn, or its online model removed: the reply stops at once with a note.

## The model asks, bava acts
The model only names tools from bava's fixed menu; bava runs them. It changes
only a page it has claimed: claiming makes the page read-only for the user
before the AI reads it, so nothing is merged; a change to an unclaimed or
locked page is refused. Claims live in memory and end on release, at the end
of a reply, on the user's Stop, or when no agent is left connected; never on
a timer. An agent session is closed for being idle only after the time the
user set in AI settings (`agentIdleMinutes`), never by default. A page is claimed by its path as the
disk spells it (`Space.Spelt`), so `notes.md` and the open `Notes.md` are one
claim on a disk that ignores case. Nothing is removed for good: Trash, never
emptied by the AI.

## Organising goes through the Files tree's code
The AI's new folders, renames, moves and Trash are asked of the window
(`agent:ask` `organise`), which runs the Files tree's own operations and link
repair; nothing moves a file another way. Go refuses what is outside the
Space or held by another; the window refuses a locked page or a folder
holding one. A rename or move is kept in memory until bava quits so ⌘Z in the
Files tree can take it back.

## Page code reads and changes pages, never Go
The open page is read and changed in its editor and scene; a page not on
screen in the background worker, with the same page readers and writers.
Never a hidden editor in the window, a second hidden window, or file text
written another way. The same code writes what the AI reads (block numbers,
element ids, the version), so a number means one block to both; Go holds
no Markdown reader. A change against a stale version is refused.

## The AI's changes are marked, the user's held
On a page the AI holds, the editor takes only transactions marked
`AI_CHANGE`, the canvas history only `mutate(recipe, 'ai')`; the user's
input, undo and redo do nothing. Canvas sizing is `canvas/fit.ts` alone, the
window's and the worker's.

## bava writes the file, the AI says what it means
bava measures text, builds page-link addresses, writes date chips, numbers
footnotes, routes arrows and sizes shapes. Colours are swatches and sizes
bava's steps; a literal colour or off-step size from the model is refused.
What each block and element allows: `ai/document-rules.ts` and
`ai/canvas-rules.ts`.

## Nothing that loads from the web is added
Web links, web cards, pictures and videos by address, and raw HTML can only be
removed by the AI, never added or changed: an address can carry the user's
text to another site on a click or a load. A rewrite keeps every web link it
does not remove.

## A model on this computer
The user picks the kind of app and bava fills in its usual address; bava
calls that one address only on Connect, choosing a model and sending, never
by itself. Every app is spoken to in the common format (`internal/model`).
bava never asks an app for more room: it reads the room the app reports,
else 4,096, the user can change it, and older messages are summarised
before a chat would pass three quarters of it. One reply runs at most 20
tool steps, then pauses holding its pages: Continue allows 20 more; Stop or a
new message ends it. Its summary comes once, when it ends.

## Online models with the user's key
The user picks a service and its usual address is filled in; bava speaks
the common format to all but Anthropic, which gets its own
(`internal/model/online.go`). A key goes to the password safe as
`online:<id>` and nowhere else: not settings, a log, an error or a chat
file; every error text passes through `model.Scrub`. A provider is built
with the environment ignored, so no address or key comes from anywhere but
AI settings. Nothing online is sent before the user ticks the consent box.

## Claims have holders
The user's agent holds its claims as `agent`, a chat's reply as
`chat:<id>`. The other may not claim or change a held page; a reply's end
releases only its own; Stop ends whichever holds the page.

## Transcripts are bava's state, not work product
`<data dir>/bava/chats/<escaped Space path>/<chat id>.jsonl`, chats per
Space, append-only (a crash costs a line; unknown keys survive). Detached
history (after a moved Space) is never deleted. The user deletes a chat
(its file goes, after a confirmation); a chat replying or holding pages is
refused until stopped.
