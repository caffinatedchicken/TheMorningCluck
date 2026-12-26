# Development status

## 2026-12-26 – 0.1.0-alpha.4
- Packages `night`, `collect` and the new `watch` (Run / Latest / Paper) are public for reuse by CLUCKIFY. cmd/cluck uses `watch`. Behaviour unchanged.

## 2026-12-26 – 0.1.0-alpha.2
- Owner test in Windows Sandbox (alpha.1, `watch -for 2m` while browsing eb.dk, Reddit, YouTube): watch,
  end time and paper worked; Firefox shown with 27 internet connections. Findings: 63 "new listeners" were
  temporary UDP ports (DNS/QUIC), and "path hidden – needs admin" was wrong in an elevated Sandbox
  (taskhostw is protected). Both fixed in alpha.2.
- Owner re-test of alpha.2 in Windows Sandbox (same kind of browsing): **passed** – no false listeners
  ("None"), temporary UDP summarised (svchost 33 ports, Firefox 25), Firefox 45 internet connections,
  admin footer correct. TEST_M1 steps 2–3 and 8 (admin) verified in Sandbox; 4–7, 9–10 still open.

## 2026-12-26 – 0.1.0-alpha.1, M1 first edition – implemented, not yet verified on Windows
- `internal/night`: records (JSON lines, flushed per snapshot, broken lines counted), differ (first snapshot =
  already there; new process, reused PID, new socket), summary and plain-text paper. Tested on Linux.
- `internal/collect`: read-only Windows snapshot via Toolhelp, QueryFullProcessImageNameW
  (PROCESS_QUERY_LIMITED_INFORMATION) and GetExtendedTcpTable/GetExtendedUdpTable (v4 + v6).
  Windows CI test must find its own listener and loopback connection.
- `cmd/cluck`: watch / paper / where / forget.
- Standard library only (no x/sys). Owner test: docs/TEST_M1.md.

## 2026-12-26 – idea and design
README, AGENTS.md, docs/DESIGN.md and ROADMAP.md written.
