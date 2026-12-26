package night

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 26, 23, 0, 0, 0, time.UTC)

func snap(sec int, procs []Proc, socks []Socket) Snapshot {
	m := map[uint32]Proc{}
	for _, p := range procs {
		m[p.PID] = p
	}
	return Snapshot{T: t0.Add(time.Duration(sec) * time.Second), Procs: m, Sockets: socks}
}

func TestDifferFirstIsPreAndThenOnlyNew(t *testing.T) {
	ff := Proc{PID: 10, Name: "firefox.exe", Exe: `C:\ff\firefox.exe`}
	var d Differ
	a := d.Next(snap(0, []Proc{ff}, []Socket{{Proto: "tcp", Local: "10.0.0.2:5000", Remote: "1.1.1.1:443", PID: 10}}))
	if len(a) != 2 || a[0].K != KindRunning || a[1].K != KindConn || !a[1].Pre {
		t.Fatalf("first snapshot: %+v", a)
	}
	// same connection again: nothing new
	if b := d.Next(snap(5, []Proc{ff}, []Socket{{Proto: "tcp", Local: "10.0.0.2:5000", Remote: "1.1.1.1:443", PID: 10}})); len(b) != 0 {
		t.Fatalf("expected nothing new, got %+v", b)
	}
	// new process, pid reuse with another name, new listener
	edge := Proc{PID: 10, Name: "msedge.exe"}
	c := d.Next(snap(10, []Proc{edge}, []Socket{{Proto: "tcp", Local: "0.0.0.0:9000", Listen: true, PID: 10}}))
	if len(c) != 2 || c[0].K != KindStart || c[0].Name != "msedge.exe" || c[1].K != KindListen || c[1].Pre || c[1].Addr != "0.0.0.0:9000" {
		t.Fatalf("third snapshot: %+v", c)
	}
}

func TestScope(t *testing.T) {
	for addr, want := range map[string]string{
		"127.0.0.1:3688": ScopeSelf, "[::1]:80": ScopeSelf, "192.168.1.5:22": ScopeLAN,
		"[fe80::1]:5353": ScopeLAN, "8.8.8.8:443": ScopeInternet, "[2a00:1450::1]:443": ScopeInternet,
		"[::ffff:127.0.0.1]:80": ScopeSelf, "garbage": ScopeInternet,
	} {
		if got := AddrScope(addr); got != want {
			t.Errorf("%s: got %s want %s", addr, got, want)
		}
	}
}

func TestRoundTripAndPaper(t *testing.T) {
	var buf bytes.Buffer
	recs := []Record{
		{T: t0, K: KindWatch, Interval: "5s", Version: "test"},
		{T: t0, K: KindRunning, PID: 10, Name: "firefox.exe"},
		{T: t0.Add(time.Hour), K: KindConn, PID: 10, Name: "firefox.exe", Exe: `C:\ff\firefox.exe`, Proto: "tcp", Addr: "34.1.2.3:443"},
		{T: t0.Add(2 * time.Hour), K: KindConn, PID: 10, Name: "firefox.exe", Exe: `C:\ff\firefox.exe`, Proto: "tcp", Addr: "34.1.2.3:443"},
		{T: t0.Add(2 * time.Hour), K: KindConn, PID: 10, Name: "firefox.exe", Exe: `C:\ff\firefox.exe`, Proto: "tcp", Addr: "127.0.0.1:3688"},
		{T: t0.Add(3 * time.Hour), K: KindStart, PID: 20, Name: "msedge.exe"},
		{T: t0.Add(4 * time.Hour), K: KindGap, Secs: 1800},
		{T: t0.Add(5 * time.Hour), K: KindListen, PID: 30, Name: "x.exe", Exe: `C:\x.exe`, Proto: "tcp", Addr: "0.0.0.0:4444"},
		{T: t0.Add(5 * time.Hour), K: KindListen, PID: 30, Name: "x.exe", Exe: `C:\x.exe`, Proto: "tcp6", Addr: "[::]:4444"},
		{T: t0.Add(5 * time.Hour), K: KindListen, PID: 10, Name: "firefox.exe", Proto: "udp", Addr: "0.0.0.0:61901"},
		{T: t0.Add(5 * time.Hour), K: KindListen, PID: 10, Name: "firefox.exe", Proto: "udp", Addr: "0.0.0.0:50534"},
		{T: t0.Add(5 * time.Hour), K: KindListen, PID: 40, Name: "y.exe", Proto: "udp", Addr: "0.0.0.0:5353"},
	}
	for _, r := range recs {
		if err := encodeTo(&buf, r); err != nil {
			t.Fatal(err)
		}
	}
	buf.WriteString(`{"t":"2026-12-27T`) // cut-off line from a crash
	res, err := Read(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != len(recs) || res.Broken != 1 {
		t.Fatalf("records %d broken %d", len(res.Records), res.Broken)
	}
	s := Summarize(res)
	if len(s.NewListeners) != 3 || len(s.UDPTemp) != 1 {
		t.Fatalf("listeners %d udptemp %d", len(s.NewListeners), len(s.UDPTemp))
	}
	if s.CleanEnd || s.TotalNewConns != 3 || len(s.Conns) != 1 || s.Conns[0].Internet != 2 || s.Conns[0].Self != 1 {
		t.Fatalf("summary: %+v", s)
	}
	p := Render(s)
	for _, want := range []string{
		"did not say goodbye", "2 to the internet", "1 to itself", "34.1.2.3:443 x2",
		"msedge.exe (path hidden by Windows)", "tcp+tcp6", "0.0.0.0:4444, [::]:4444",
		"UDP ON TEMPORARY PORTS", "2 ports  50534-61901", "0.0.0.0:5353", "without admin rights", "Not watching", "30 min", "1 line in the night file",
		"Nothing seen is not the same as nothing happened",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("paper lacks %q\n%s", want, p)
		}
	}
}

func TestEmptyPaper(t *testing.T) {
	if p := Render(Summarize(ReadResult{})); !strings.Contains(p, "Nothing was recorded") {
		t.Fatal(p)
	}
}

func TestEdition(t *testing.T) {
	for h, want := range map[int]string{0: "Night edition", 6: "Morning edition", 12: "Afternoon edition", 20: "Evening edition", 23: "Night edition"} {
		if got := Edition(time.Date(2026, 12, 26, h, 0, 0, 0, time.UTC)); got != want {
			t.Errorf("%d: %s", h, got)
		}
	}
}
