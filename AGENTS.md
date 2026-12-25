# Rules for contributors and AI agents

Read README.md and docs/DESIGN.md first. These rules are requirements.

## Working method
- **One milestone at a time.** Do not start the next before the current one is verified on Windows and
  recorded in DEVELOPMENT_STATUS.md.
- **Do not claim what is not verified.** "Implemented" and "verified on Windows" are separate states.
- Repeated test attempts must not hide instability: if something only works on the second try, that is a finding.

## The paper must stay honest
- Every headline is backed by a stored fact and shows it (or links to it). No invented numbers.
- Humour may describe a fact; it may never exaggerate, guess intent or call something malware.
- The paper always states the watch window and the polling interval, and says what it could not see.
- "Nothing seen" is never written as "nothing happened".

## Code
- Go, `gofmt`, `go vet` clean. Standard library + `golang.org/x/sys/windows` only until a docs/RESEARCH.md
  entry says otherwise (licence – GPLv3-compatible only –, maintenance, size, why).
- **Read-only.** The tool never blocks, kills, changes or deletes anything on the system.
- **No network code at all.** No telemetry, no update check, no lookups (no reverse DNS, no GeoIP service).
- Data stays in the user's profile folder; the user can delete it with one click/command.

## Never
- Change Windows, firewall, VPN or antivirus settings, or work around UAC or security software.
- Load a driver or require administrator rights for the basic paper.

## Communication
Documentation in English. The project owner communicates in Danish.
