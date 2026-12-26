# M1 test – first edition

Download `cluck.exe` from the release, put it in a folder, open a terminal (PowerShell or Windows Terminal)
in that folder. Run tests 1–5 **without** admin first.

1. **Help:** `.\cluck.exe` prints the commands. `.\cluck.exe version` prints the version.
2. **Short watch:** `.\cluck.exe watch -for 2m`. While it runs, open a web page in Firefox.
   Expected: the counter on the line ticks; after 2 minutes "Good morning. Watch ended (reached the end time)".
3. **Paper:** `.\cluck.exe paper`. Expected: watch window ~2 min, "every 5s", Firefox under
   CONNECTIONS with internet addresses, and the footer "WHAT THIS PAPER CANNOT SEE". A `.txt` is saved.
4. **Ctrl+C:** `.\cluck.exe watch`, wait 30 s, press Ctrl+C. Expected: "stopped by you". `paper` has no
   "did not say goodbye" line.
5. **Closed window:** `.\cluck.exe watch`, wait 30 s, close the terminal window with the X. Open a new
   terminal, run `paper`. Expected: either a clean end, or the line "The watch did not say goodbye" –
   never a crash or an empty paper.
6. **Sleep gap:** `.\cluck.exe watch`, put the PC to sleep for a few minutes, wake it, Ctrl+C, `paper`.
   Expected: a "Not watching … the PC slept" line with roughly the right length.
7. **New listener:** start `watch`, then start something that listens (e.g. CluckingFiles, or
   `python -m http.server`), wait 10 s, Ctrl+C, `paper`. Expected: it under NEW LISTENING SOCKETS.
8. **Admin:** run 2–3 in an admin terminal. Expected: no "(path hidden …)" for most programs, and the footer
   line about admin rights is gone.
9. **A real session:** right after starting the PC, `.\cluck.exe watch -for 3h`, then `paper`. (The PC is off at night; the first hours after start-up are the chattiest anyway.)
10. **Forget:** `.\cluck.exe forget`, type something else → "Nothing deleted". Again, type DELETE → "Forgotten".

Also note how much CPU it uses in Task Manager during a watch (expected: close to 0 %).
