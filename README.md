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

**Idea and design stage. There is no working program yet.** Everything below is the plan.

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
avis. Det blokerer intet og sender intet nogen steder hen. Endnu kun idé og design.

See [docs/DESIGN.md](docs/DESIGN.md) and [ROADMAP.md](ROADMAP.md).
