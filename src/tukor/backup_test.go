package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// testDirs points Tükör at two empty folders and installs apps with the given data files.
func testDirs(t *testing.T, apps map[string]map[string]string) {
	t.Helper()
	oldData, oldApps := dataDir, appsDir
	dataDir, appsDir = t.TempDir(), t.TempDir()
	t.Cleanup(func() { dataDir, appsDir = oldData, oldApps })
	for id, files := range apps {
		write(t, filepath.Join(appsDir, id, "umbrel-app.yml"), "id: "+id+"\nname: "+id+"\nversion: \"1.0.0\"\nport: 4000\n")
		for p, body := range files {
			write(t, filepath.Join(dataPath(id), p), body)
		}
	}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The main server makes its own backup, without any standby.
func TestBackupOnMain(t *testing.T) {
	testDirs(t, map[string]map[string]string{
		"adam-csaszko-foglalasok": {"db.json": `{"a":1}`, "sub/photo.webp": "kep", "half.json.tmp": "x"},
		"adam-router":             {"x.json": "{}"}, // mode "off" by default
		"adam-vitals":             {"y.json": "{}"}, // only forwarded
		"adam-szikra":             {"z.json": "{}"}, // switched off by hand
	})
	n := &Node{cfg: Config{Role: "primary", Apps: map[string]string{"adam-szikra": "off"}}, sessions: map[string]time.Time{}}
	n.dailyBackup()
	day := time.Now().Format("2006-01-02")
	dir := filepath.Join(dataDir, "backups", "daily-"+day)
	if n.st.LastBackup != day || n.st.BackupErr != "" || n.st.BackupApps != 1 {
		t.Fatalf("state: %+v", n.st)
	}
	if read(t, filepath.Join(dir, "adam-csaszko-foglalasok", "db.json")) != `{"a":1}` || read(t, filepath.Join(dir, "adam-csaszko-foglalasok", "sub", "photo.webp")) != "kep" {
		t.Fatal("the copy differs")
	}
	if fi, _ := os.Stat(filepath.Join(dir, "adam-csaszko-foglalasok", "db.json")); fi.Mode().Perm() != 0o600 {
		t.Errorf("the copy is readable by others: %v", fi.Mode())
	}
	if _, err := os.Stat(filepath.Join(dir, "adam-csaszko-foglalasok", "half.json.tmp")); err == nil {
		t.Error("half-written files don't belong in it")
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 1 {
		t.Errorf("only synced apps belong in it, got %d folders", len(ents))
	}
	// once a day
	write(t, filepath.Join(dataPath("adam-csaszko-foglalasok"), "db.json"), `{"a":2}`)
	n.dailyBackup()
	if read(t, filepath.Join(dir, "adam-csaszko-foglalasok", "db.json")) != `{"a":1}` {
		t.Error("a second backup on the same day replaced the first")
	}
}

// Fourteen days: old ones go, unchanged files share their room, and a later change of the live
// file never reaches an earlier backup.
func TestBackupHistory(t *testing.T) {
	testDirs(t, map[string]map[string]string{"adam-a": {"big.webp": strings.Repeat("k", 5000), "db.json": `{"v":0}`}})
	root := filepath.Join(dataDir, "backups")
	os.MkdirAll(filepath.Join(root, "tmp-daily", "adam-a"), 0o700) // left over from a power cut
	os.MkdirAll(filepath.Join(root, "return-1"), 0o700)            // files kept aside by a hand-back
	for i := 1; i <= 20; i++ {
		write(t, filepath.Join(dataPath("adam-a"), "db.json"), fmt.Sprintf(`{"v":%d}`, i))
		os.Chtimes(filepath.Join(dataPath("adam-a"), "db.json"), time.Now(), time.Now().Add(time.Duration(i)*time.Minute))
		if err := makeBackup(root, fmt.Sprintf("daily-2026-12-%02d", i), []string{"adam-a"}); err != nil {
			t.Fatal(err)
		}
		prune(backupPrefix, keepDaily)
	}
	ents, _ := os.ReadDir(root)
	if len(ents) != keepDaily+1 { // + return-1
		t.Fatalf("%d folders left", len(ents))
	}
	for i := 7; i <= 20; i++ {
		if got := read(t, filepath.Join(root, fmt.Sprintf("daily-2026-12-%02d", i), "adam-a", "db.json")); got != fmt.Sprintf(`{"v":%d}`, i) {
			t.Errorf("day %d holds %s", i, got)
		}
	}
	a, _ := os.Stat(filepath.Join(root, "daily-2026-12-19", "adam-a", "big.webp"))
	b, _ := os.Stat(filepath.Join(root, "daily-2026-12-20", "adam-a", "big.webp"))
	live, _ := os.Stat(filepath.Join(dataPath("adam-a"), "big.webp"))
	if !os.SameFile(a, b) || os.SameFile(b, live) {
		t.Error("an unchanged file should be shared between backups, never with the live one")
	}
}

func TestBackupError(t *testing.T) {
	testDirs(t, map[string]map[string]string{"adam-a": {"db.json": "{}"}})
	write(t, filepath.Join(dataDir, "backups"), "a file is in the way")
	n := &Node{cfg: Config{Role: "primary"}}
	n.dailyBackup()
	n.dailyBackup()
	if n.st.BackupErr == "" || n.st.LastBackup != "" || len(n.events) != 1 {
		t.Fatalf("a failed backup must be reported once: %+v, %d events", n.st.BackupErr, len(n.events))
	}
	os.Remove(filepath.Join(dataDir, "backups"))
	n.dailyBackup()
	if n.st.BackupErr != "" || n.st.LastBackup == "" || len(n.events) != 2 {
		t.Fatal("it must recover by itself")
	}
}

func login(n *Node, addr, pw string) int {
	r := httptest.NewRequest("POST", "/ui/login", strings.NewReader(`{"password":"`+pw+`"}`))
	r.Header.Set("X-Tukor", "1")
	r.RemoteAddr = addr
	w := httptest.NewRecorder()
	n.uiAPI(w, r)
	return w.Code
}

// Many guesses at the same moment: only the first few are looked at.
func TestLoginLimit(t *testing.T) {
	testDirs(t, nil)
	old := failPause
	failPause = 0
	defer func() { failPause = old }()
	n := &Node{cfg: Config{Role: "primary", Salt: "so", PassHash: hashPass("jojelszo", "so")}, sessions: map[string]time.Time{}}
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := map[int]int{}
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := login(n, "192.168.1.66:5000", "talalgatas")
			mu.Lock()
			got[c]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if got[401] != tryMax || got[429] != 60-tryMax {
		t.Fatalf("60 guesses at once: %v", got)
	}
	if c := login(n, "192.168.1.66:5001", "jojelszo"); c != http.StatusTooManyRequests {
		t.Errorf("the guessing address got in: %d", c)
	}
	if c := login(n, "192.168.1.20:5000", "jojelszo"); c != 200 {
		t.Errorf("another device is locked out: %d", c)
	}
	// a right password clears the slips before it
	for i := 0; i < 3; i++ {
		for j := 0; j < tryMax-1; j++ {
			login(n, "192.168.1.20:5000", "elgepeltem")
		}
		if c := login(n, "192.168.1.20:5000", "jojelszo"); c != 200 {
			t.Fatalf("round %d: %d", i, c)
		}
	}
	// one IPv6 machine can't get more tries by changing its address
	for i := 0; i < tryMax; i++ {
		login(n, fmt.Sprintf("[2001:db8:1:2::%x]:5000", i+1), "talalgatas")
	}
	if c := login(n, "[2001:db8:1:2::99]:5000", "jojelszo"); c != 429 {
		t.Errorf("IPv6: %d", c)
	}
	if c := login(n, "[2001:db8:1:3::1]:5000", "jojelszo"); c != 200 {
		t.Errorf("another IPv6 network: %d", c)
	}
}

// A new password logs every other device out and keeps this one in.
func TestPasswordChange(t *testing.T) {
	testDirs(t, nil)
	old := failPause
	failPause = 0
	defer func() { failPause = old }()
	n := &Node{cfg: Config{Role: "primary", Salt: "so", PassHash: hashPass("jojelszo", "so")}, sessions: map[string]time.Time{
		"enyem": time.Now().Add(time.Hour), "masik": time.Now().Add(time.Hour)}}
	change := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/ui/password", strings.NewReader(body))
		r.Header.Set("X-Tukor", "1")
		r.AddCookie(&http.Cookie{Name: "tukor", Value: "enyem"})
		w := httptest.NewRecorder()
		n.uiAPI(w, r)
		return w
	}
	if w := change(`{"old":"rossz","new":"ujjelszo9"}`); w.Code != 400 || len(n.sessions) != 2 {
		t.Fatalf("wrong old password: %d %s", w.Code, w.Body)
	}
	w := change(`{"old":"jojelszo","new":"ujjelszo9"}`)
	if w.Code != 200 || len(n.sessions) != 1 || n.sessions["masik"] != (time.Time{}) {
		t.Fatalf("change: %d %s, %d sessions", w.Code, w.Body, len(n.sessions))
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(w.Result().Cookies()[0])
	if !n.loggedIn(r) {
		t.Error("this device should stay logged in")
	}
	if login(n, "192.168.1.20:5000", "jojelszo") != 401 || login(n, "192.168.1.20:5000", "ujjelszo9") != 200 {
		t.Error("the new password should replace the old one")
	}
}
