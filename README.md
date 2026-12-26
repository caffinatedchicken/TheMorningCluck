# The Morning Cluck

*All the news your PC didn't want you to know.*

A small, read-only Windows tool from **The BAWK Collective**. While you sleep, it quietly notes what your
PC does – which programs wake up, who connects where, what starts listening, what got installed or set
to start with Windows. In the morning it prints a little newspaper:

> **THE MORNING CLUCK – Saturday 26 December**
> **Front page:** Edge tried to come back at 03:14. Third time this week.
> **Home news:** Firefox sent 47 greetings to Mozilla. None of them answered.
> **Business:** Windows Update downloaded 1.2 GB and decided not to mention it.
> **Quiet corner:** Nothing new is listening on a port. Clear and dry.

## Honest status

**Early alpha (0.1.0-alpha.1): the first edition works – facts only, no jokes yet.** The newspaper look and the baseline ("what is new for this PC") are still plans. Not yet verified on Windows by the owner.

- One maintainer, one test PC, mostly AI-written code (Claude, Anthropic), tested by a human and not
  independently reviewed.
- It **watches and reports; it never blocks, changes or deletes anything.** For blocking, use a firewall
  (or [CLUCKIFY](https://github.com/caffinatedchicken/Cluckify)).
- It **polls** (takes snapshots). A connection that opens and closes between two snapshots can be missed.
  The paper says how often it looked, so "nothing seen" never pretends to mean "nothing happened".
- It is **not an antivirus** and cannot tell good from bad. It tells you what is *new* or *unusual on your
  PC*, and you decide. Funny headlines never replace the plain facts underneath them.

## Principles

- **Nothing leaves your PC.** No telemetry, no update check, no cloud, no AI service. The headlines come
  from fixed local templates.
- Runs as a normal user. No driver, no service required, no administrator rights for the basic paper.
- Every headline links to the raw facts it came from (time, program path, address, port).
- Free and open source, GPLv3.

## Kort på dansk

Et lille, læs-kun Windows-værktøj: mens du sover, noterer det, hvad din pc laver, og om morgenen får du en
avis. Det blokerer intet og sender intet nogen steder hen. Første udgave: kun fakta, ingen jokes endnu.

See [docs/DESIGN.md](docs/DESIGN.md) and [ROADMAP.md](ROADMAP.md).

## Inside CLUCKIFY

Since CLUCKIFY 0.3.1-rc.2 the paper also lives on CLUCKIFY's **Morning paper** page: a start button, a duration and
the paper on the page. Same engine (`night`, `collect`, `watch`) and the same data folder, so `cluck paper` prints a
watch started from CLUCKIFY and the other way round.

## Try it (alpha)

```
cluck watch -until 08:00     # before bed
cluck paper                  # in the morning
cluck forget                 # delete everything it stored
```
