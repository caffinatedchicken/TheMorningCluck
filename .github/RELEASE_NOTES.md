## The Morning Cluck 0.1.0-alpha.4 – first edition (facts only)

New in alpha.4: the engine moved into reusable packages (`night`, `collect`, `watch`) so CLUCKIFY can show the
paper on its own page with a start button. Both share `%LOCALAPPDATA%\TheMorningCluck`, so `cluck paper` can print a
watch started from CLUCKIFY and the other way round. No change to what is watched or printed.


**Early alpha, not code-signed** (SmartScreen will warn). Check `cluck.exe` against `cluck.exe.sha256`.

New in alpha.3: the paper is named after when the watch began (Morning / Afternoon / Evening / Night
edition), and sections say "during the watch" instead of "during the night" – a PC that is off at night is fine.

From alpha.2, from the first Sandbox test:
- UDP sockets on temporary ports (49152–65535) get their own short section, one line per program
  ("33 ports 50534–65176 firefox.exe"). They are usually DNS lookups, QUIC/HTTP3 or discovery, not servers.
  NEW LISTENING SOCKETS now only shows TCP listeners and UDP on fixed ports.
- The same program listening on IPv4 and IPv6 on one port is one line (`tcp+tcp6`).
- A hidden path now says "path hidden by Windows" – protected processes hide it even from admin –
  and the footer says whether the watch ran with admin rights.

From alpha.1: `cluck watch` (read-only snapshots every 5 s, `-until 08:00` / `-for 9h`), `cluck paper`
(connections per program, listeners, programs that started, sleep gaps, what it cannot see), `cluck forget`.
It never blocks, changes or sends anything. Test steps: docs/TEST_M1.md.
