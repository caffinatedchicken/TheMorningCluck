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
- **Ideas:** CLUCKIFY log section; ETW for real-time; weekly edition; BAWK skins.
