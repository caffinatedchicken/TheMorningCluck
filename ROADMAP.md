# Roadmap

Nothing here has a date. One milestone at a time.

- **M1 – First edition:** watcher for connections + processes, a plain-text paper with facts only
  (no jokes yet), watch window and interval in the footer.
- **M2 – Baseline:** "new / unusual / changed" logic, SHA-256 of executables, "as usual" section.
  Plus **direction**: a connection whose local port is one the same program listens on came *in*; an
  inbound connection from the internet is front-page news. Optional: read the Windows Firewall log of
  dropped inbound attempts (only if the user has turned logging on; needs admin) – "Windows Firewall
  turned away 3 attempts from outside". Calm by design: no live attack map, one paper, news only when new.
  Idea borrowed from Windows Firewall Control's learning mode (as an idea, not code): show whether a new
  program is **digitally signed** and by whom (WinVerifyTrust, local check only – revocation lookups off,
  because they go online). "Unsigned and new" weighs more than "signed by Mozilla and new".
- **M3 – The newspaper:** HTML layout, headline templates (Danish and English), each linked to its facts.
- **M4 – Property section:** Run keys, Startup folders, services, scheduled tasks.
- **M5 – Business section:** Windows Update / install events from the Event Log.
- **M6 – Police report (bad-reputation lists, offline):** check every remote address against IP lists
  downloaded *beforehand* – never ask a service about each address, because that would tell a third party
  every address your PC talked to. Candidates: Spamhaus DROP (free, credit required), abuse.ch Feodo Tracker,
  the AbuseIPDB blacklist download (free account and key). The download is done by CLUCKIFY (it already has
  list downloads) or a separate opt-in tool; `cluck` itself stays network-free and only reads the files.
  Wording: "on list X since <date>", never "malware". Shows list age; an old list is said to be old.
- **Who started it (from the first real paper, 2026-12-26):** for programs that start often, record the
  parent process (and, if readable, the command line). The first paper showed PING.EXE 87 times in 15 minutes;
  the owner traced it by hand to Filen's `rclone\monitor.v3.drive.bat` – `ping -n 11 127.0.0.1` is the old
  batch-file trick for "wait 10 seconds", not network traffic. The paper should say "87x PING.EXE, started by
  cmd.exe running monitor.v3.drive.bat (Filen)" by itself, and group a known sleep-ping to 127.0.0.1 as such.
- **Name the gateway:** when CLUCKIFY runs, list Cluckify.exe as "CLUCKIFY – carried traffic for proxied and
  locked programs" so it does not look like the chattiest program itself.
- **Ideas:** CLUCKIFY log section; ETW for real-time; weekly edition; BAWK skins.
