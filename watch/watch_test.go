package watch

import (
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRunStopAndPaper(t *testing.T) {
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("LocalAppData", dir)
	} else {
		t.Setenv("XDG_CACHE_HOME", dir)
		t.Setenv("HOME", dir)
	}
	stop := make(chan struct{})
	go func() { time.Sleep(1500 * time.Millisecond); close(stop) }()
	path, reason, err := Run(Options{Every: time.Second, Version: "test"}, stop)
	if err != nil || reason != "stopped by you" || !strings.HasPrefix(path, dir) {
		t.Fatalf("run: %q %q %v", path, reason, err)
	}
	if l, err := Latest(); err != nil || l != path {
		t.Fatalf("latest: %q %v", l, err)
	}
	text, saved, err := Paper(path)
	if err != nil || !strings.Contains(text, "THE MORNING CLUCK") {
		t.Fatalf("paper: %v\n%s", err, text)
	}
	if _, err := os.Stat(saved); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text, "did not say goodbye") {
		t.Fatal("clean stop reported as unclean")
	}
}

func TestRunRejectsTinyInterval(t *testing.T) {
	if _, _, err := Run(Options{Every: time.Millisecond}, make(chan struct{})); err == nil {
		t.Fatal("want error")
	}
}
