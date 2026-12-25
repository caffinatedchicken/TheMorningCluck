// Command cluck watches what the PC does overnight and prints The Morning Cluck.
// Read-only and offline: it never blocks, changes or sends anything.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/caffinatedchicken/TheMorningCluck/internal/collect"
	"github.com/caffinatedchicken/TheMorningCluck/internal/night"
	"github.com/caffinatedchicken/TheMorningCluck/internal/version"
)

const usage = `The Morning Cluck %s - all the news your PC didn't want you to know.

  cluck watch [-every 5s] [-until 08:00 | -for 9h]   watch until then (or Ctrl+C)
  cluck paper [-night FILE]                          print the paper for the latest night
  cluck where                                        show where nights and papers are kept
  cluck forget                                       delete all nights and papers (asks first)

Read-only and offline: it never blocks, changes or sends anything.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Printf(usage, version.Version)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "watch":
		err = watch(os.Args[2:])
	case "paper":
		err = paper(os.Args[2:])
	case "where":
		var d string
		if d, err = dataDir(); err == nil {
			fmt.Println(d)
		}
	case "forget":
		err = forget()
	case "version", "-v", "--version":
		fmt.Println(version.Version)
	default:
		fmt.Printf(usage, version.Version)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cluck:", err)
		os.Exit(1)
	}
}

func dataDir() (string, error) {
	base, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "TheMorningCluck"), nil
}

func nightsDir() (string, error) {
	d, err := dataDir()
	if err != nil {
		return "", err
	}
	d = filepath.Join(d, "nights")
	return d, os.MkdirAll(d, 0o700)
}

// nextClock returns the next time the clock shows hh:mm.
func nextClock(now time.Time, hhmm string) (time.Time, error) {
	t, err := time.ParseInLocation("15:04", hhmm, now.Location())
	if err != nil {
		return time.Time{}, fmt.Errorf("-until wants a time like 08:00")
	}
	at := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, now.Location())
	if !at.After(now) {
		at = at.AddDate(0, 0, 1)
	}
	return at, nil
}

func watch(args []string) error {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	every := fs.Duration("every", 5*time.Second, "time between snapshots (1s or more)")
	until := fs.String("until", "", "stop at this clock time, e.g. 08:00")
	forDur := fs.Duration("for", 0, "stop after this long, e.g. 9h")
	fs.Parse(args)
	if *every < time.Second {
		return errors.New("-every must be at least 1s")
	}
	if *until != "" && *forDur != 0 {
		return errors.New("use -until or -for, not both")
	}
	start := time.Now()
	var stopAt time.Time
	if *until != "" {
		at, err := nextClock(start, *until)
		if err != nil {
			return err
		}
		stopAt = at
	} else if *forDur > 0 {
		stopAt = start.Add(*forDur)
	}

	dir, err := nightsDir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, start.Format("2006-01-02_1504")+".jsonl")
	w, err := night.Create(path)
	if err != nil {
		return err
	}
	defer w.Close()

	admin := collect.Elevated()
	if err := w.Write(night.Record{T: start, K: night.KindWatch, Interval: every.String(), Version: version.Version, Admin: admin}); err != nil {
		return err
	}
	fmt.Printf("The Morning Cluck is watching (every %s). Writing to\n  %s\n", every, path)
	if !stopAt.IsZero() {
		fmt.Printf("Stops by itself at %s. ", stopAt.Format("Mon 15:04"))
	}
	fmt.Println("Ctrl+C stops it. Nothing is blocked, changed or sent anywhere.")
	if !admin {
		fmt.Println("(No admin rights: some program paths will show as hidden. That is fine.)")
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM) // SIGTERM = window closed, logoff, shutdown
	col := collect.New()
	var d night.Differ
	tick := time.NewTicker(*every)
	defer tick.Stop()
	var last, lastTick time.Time
	snaps, news := 0, 0

	take := func() error {
		s, err := col.Take()
		now := s.T
		if now.IsZero() {
			now = time.Now()
		}
		var recs []night.Record
		// Wall-clock gap: the PC slept, hibernated or the process was paused.
		if !last.IsZero() {
			if gap := now.Round(0).Sub(last.Round(0)); gap > 3**every {
				recs = append(recs, night.Record{T: now, K: night.KindGap, Secs: int64(gap.Seconds())})
			}
		}
		last = now
		if err != nil {
			recs = append(recs, night.Record{T: now, K: night.KindError, Note: err.Error()})
		} else {
			snaps++
			nr := d.Next(s)
			if snaps > 1 {
				news += len(nr)
			}
			recs = append(recs, nr...)
		}
		if now.Sub(lastTick) >= time.Minute {
			recs = append(recs, night.Record{T: now, K: night.KindTick})
			lastTick = now
		}
		return w.Write(recs...)
	}

	if err := take(); err != nil {
		return err
	}
	reason := ""
	for reason == "" {
		select {
		case <-sig:
			reason = "stopped by you"
		case <-tick.C:
			if !stopAt.IsZero() && !time.Now().Before(stopAt) {
				reason = "reached the end time"
				break
			}
			if err := take(); err != nil {
				return err
			}
			fmt.Printf("\r%s  %d snapshots, %d new things  ", time.Now().Format("15:04:05"), snaps, news)
		}
	}
	if err := w.Write(night.Record{T: time.Now(), K: night.KindEnd, Note: reason}); err != nil {
		return err
	}
	fmt.Printf("\nGood morning. Watch ended (%s). Run: cluck paper\n", reason)
	return nil
}

func latestNight() (string, error) {
	dir, err := nightsDir()
	if err != nil {
		return "", err
	}
	m, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return "", err
	}
	if len(m) == 0 {
		return "", errors.New("no nights recorded yet. Start one with: cluck watch")
	}
	sort.Strings(m) // names are timestamps
	return m[len(m)-1], nil
}

func paper(args []string) error {
	fs := flag.NewFlagSet("paper", flag.ExitOnError)
	file := fs.String("night", "", "night file (default: the latest)")
	fs.Parse(args)
	path := *file
	if path == "" {
		var err error
		if path, err = latestNight(); err != nil {
			return err
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	res, err := night.Read(f)
	f.Close()
	if err != nil {
		return err
	}
	text := night.Render(night.Summarize(res))
	out := strings.TrimSuffix(path, ".jsonl") + ".txt"
	if err := os.WriteFile(out, []byte(strings.ReplaceAll(text, "\n", "\r\n")), 0o600); err != nil {
		return err
	}
	fmt.Print(text)
	fmt.Printf("\n(Saved as %s)\n", out)
	return nil
}

func forget() error {
	d, err := dataDir()
	if err != nil {
		return err
	}
	if _, err := os.Stat(d); errors.Is(err, os.ErrNotExist) {
		fmt.Println("Nothing to forget.")
		return nil
	}
	fmt.Printf("This deletes every night and paper in\n  %s\nType DELETE to confirm: ", d)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if strings.TrimSpace(line) != "DELETE" {
		fmt.Println("Nothing deleted.")
		return nil
	}
	if err := os.RemoveAll(d); err != nil {
		return err
	}
	fmt.Println("Forgotten.")
	return nil
}
