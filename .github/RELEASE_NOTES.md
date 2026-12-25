## The Morning Cluck 0.1.0-alpha.1 – first edition (facts only)

**Early alpha, not code-signed** (SmartScreen will warn). Check `cluck.exe` against `cluck.exe.sha256`.

- `cluck watch` takes a read-only snapshot of processes and TCP/UDP sockets every 5 s and stores what is new
  in `%LOCALAPPDATA%\TheMorningCluck\nights`. `-until 08:00` or `-for 9h` stops it by itself; Ctrl+C too.
- `cluck paper` prints the paper for the latest night and saves it as a `.txt` next to it: connections per
  program (internet / local network / itself), new listening sockets, programs that started, sleep gaps,
  and what the paper could not see.
- `cluck forget` deletes all nights and papers after you type DELETE.

It never blocks, changes or sends anything, and needs no admin rights (without them some paths are hidden).
No jokes yet – they come when the facts are proven. Test steps: docs/TEST_M1.md.
