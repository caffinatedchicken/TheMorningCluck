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
	"strings"
	"syscall"
	"time"

	"github.com/caffinatedchicken/TheMorningCluck/collect"
	"github.com/caffinatedchicken/TheMorningCluck/internal/version"
	"github.com/caffinatedchicken/TheMorningCluck/watch"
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
		err = watchCmd(os.Args[2:])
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

func dataDir() (string, error) { return watch.DataDir() }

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

func watchCmd(args []string) error {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	every := fs.Duration("every", 5*time.Second, "time between snapshots (1s or more)")
	until := fs.String("until", "", "stop at this clock time, e.g. 08:00")
	forDur := fs.Duration("for", 0, "stop after this long, e.g. 9h")
	fs.Parse(args)
	if *until != "" && *forDur != 0 {
		return errors.New("use -until or -for, not both")
	}
	opt := watch.Options{Every: *every, Version: version.Version}
	if *until != "" {
		at, err := nextClock(time.Now(), *until)
		if err != nil {
			return err
		}
		opt.StopAt = at
	} else if *forDur > 0 {
		opt.StopAt = time.Now().Add(*forDur)
	}
	fmt.Printf("The Morning Cluck is watching (every %s).\n", *every)
	if !opt.StopAt.IsZero() {
		fmt.Printf("Stops by itself at %s. ", opt.StopAt.Format("Mon 15:04"))
	}
	fmt.Println("Ctrl+C stops it. Nothing is blocked, changed or sent anywhere.")
	if !collect.Elevated() {
		fmt.Println("(No admin rights: some program paths will show as hidden. That is fine.)")
	}
	opt.Progress = func(snaps, news int) {
		fmt.Printf("\r%s  %d snapshots, %d new things  ", time.Now().Format("15:04:05"), snaps, news)
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM) // SIGTERM = window closed, logoff, shutdown
	stop := make(chan struct{})
	go func() { <-sig; close(stop) }()
	path, reason, err := watch.Run(opt, stop)
	if err != nil {
		return err
	}
	fmt.Printf("\nGood morning. Watch ended (%s). Written to\n  %s\nRun: cluck paper\n", reason, path)
	return nil
}

func paper(args []string) error {
	fs := flag.NewFlagSet("paper", flag.ExitOnError)
	file := fs.String("night", "", "night file (default: the latest)")
	fs.Parse(args)
	path := *file
	if path == "" {
		var err error
		if path, err = watch.Latest(); err != nil {
			return fmt.Errorf("%w. Start one with: cluck watch", err)
		}
	}
	text, saved, err := watch.Paper(path)
	if err != nil {
		return err
	}
	fmt.Print(text)
	fmt.Printf("\n(Saved as %s)\n", saved)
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
