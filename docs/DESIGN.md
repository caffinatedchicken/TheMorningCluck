# Design

## What it is
A watcher (`cluck-watch`) that runs in the user session during a chosen window (e.g. 23:00–08:00) and
stores small snapshots, and a printer (`cluck-paper`) that compares the night with what is *normal for
this PC* and writes a local HTML newspaper. Both read-only, no network.

## What it looks at (user mode, no admin unless noted)

| Source | Windows API | Gives the paper |
|---|---|---|
| TCP/UDP connections and listeners | `GetExtendedTcpTable` / `GetExtendedUdpTable` (iphlpapi) | who connected where, new listening ports |
| Processes | Toolhelp snapshot + `QueryFullProcessImageNameW` | which programs woke up, new executables (path, size, SHA-256) |
| Start-with-Windows | Run/RunOnce keys, Startup folders | "new tenant moved in" – persistence changes |
| Scheduled tasks | Task Scheduler COM (later) | new or changed tasks |
| Services | Service Control Manager (read) | new services, changed start type |
| Windows Update / installs | Event Log read (later) | what got installed overnight |

Some process paths of other users/SYSTEM need administrator rights to read. Without them the paper says
"(path hidden – needs admin)" instead of guessing.

## Known limits (printed in the paper's footer)
- Polling every N seconds (default 5) misses very short connections. Real-time would need ETW, which is a
  later, separate decision.
- Remote addresses are shown as numbers; no lookups, because a lookup is network traffic.
- DNS names come only from what Windows already has locally (later: DNS client cache), never from asking.
- It does not see inside traffic and cannot know *why* a program connected.

## Baseline – what is "news"?
The first nights only build a baseline. After that a fact is news when it is **new** (never seen before on
this PC), **unusual** (far more than normal) or **changed** (same name, different file hash). Everything
else goes to a short "as usual" section.

## Sections
Front page (most surprising), Home news (connections), Business (updates/installs), Property (new
start-with-Windows entries, services, tasks), Obituaries (things that disappeared), Weather (listening
ports), Quiet corner (things that behaved). Footer: watch window, interval, what was not visible.

## Storage
`%LOCALAPPDATA%\TheMorningCluck\` – one compact JSON-lines file per night, papers as HTML.
Kept 30 days by default. One command deletes everything.

## Later, optional: CLUCKIFY
Read CLUCKIFY's own local log (read-only) to add "blocked by CLUCKIFY" facts. No dependency: the paper
works without CLUCKIFY.

## Later: reputation lists (M6)
Per-address lookups (AbuseIPDB check API and similar) are ruled out: each lookup sends one of your
contacts to a third party, needs an API key, and the free quota is small compared with a busy session
(42 distinct addresses in 2 minutes in the first Sandbox test). Instead, whole lists are downloaded and
matched locally, the same way CLUCKIFY uses blocklists. A hit is a lead, not a verdict.
