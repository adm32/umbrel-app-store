package main

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type order struct {
	ID       int       `json:"id"`
	Created  time.Time `json:"created"`
	Name     string    `json:"name"`
	Phone    string    `json:"phone"`
	Status   string    `json:"status"`
	StatusAt time.Time `json:"status_at"`
	Token    string    `json:"token,omitempty"`
}

type orderFile struct {
	Orders   []*order `json:"orders"`
	NextID   int      `json:"next_id"`
	PriceVer int      `json:"price_ver,omitempty"`
}

var t0 = time.Date(2026, 12, 14, 17, 0, 0, 0, time.UTC)

func baseOrders() orderFile {
	f := orderFile{NextID: 121, PriceVer: 3}
	for i := 118; i <= 120; i++ {
		f.Orders = append(f.Orders, &order{ID: i, Created: t0.Add(time.Duration(i-130) * time.Minute), Name: "Régi", Phone: "06301", Status: "new", StatusAt: t0, Token: "tok" + string(rune('a'+i-118))})
	}
	return f
}

func mustJSON(t *testing.T, v any) []byte {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Split: both machines took orders with the same numbers. Nothing may be lost.
func TestMergeOrders(t *testing.T) {
	ours, theirs := baseOrders(), baseOrders()
	ours.Orders[2].Status, ours.Orders[2].StatusAt = "preparing", t0.Add(time.Hour) // the kitchen accepted #120
	ours.Orders = append(ours.Orders, &order{ID: 121, Created: t0.Add(2 * time.Hour), Name: "Kovács", Phone: "06302", Status: "new", StatusAt: t0.Add(2 * time.Hour), Token: "main1"})
	ours.NextID = 122
	theirs.Orders[0].Status, theirs.Orders[0].StatusAt = "rejected", t0.Add(90*time.Minute) // #118 changed on the standby
	theirs.Orders = append(theirs.Orders,
		&order{ID: 121, Created: t0.Add(100 * time.Minute), Name: "Nagy", Phone: "06303", Status: "new", StatusAt: t0.Add(100 * time.Minute), Token: "sb1"},
		&order{ID: 122, Created: t0.Add(110 * time.Minute), Name: "Szabó", Phone: "06304", Status: "new", StatusAt: t0.Add(110 * time.Minute), Token: "sb2"})
	theirs.NextID = 123

	out, added, ok := mergeRecords(mustJSON(t, ours), mustJSON(t, theirs))
	if !ok || added != 2 {
		t.Fatalf("ok=%v added=%d", ok, added)
	}
	var m orderFile
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	byTok := map[string]*order{}
	seen := map[int]bool{}
	for _, o := range m.Orders {
		byTok[o.Token] = o
		if seen[o.ID] {
			t.Errorf("két rendelés ugyanazzal a számmal: #%d", o.ID)
		}
		seen[o.ID] = true
	}
	if len(m.Orders) != 6 {
		t.Fatalf("%d rendelés, várt 6", len(m.Orders))
	}
	if byTok["tokc"].Status != "preparing" || byTok["toka"].Status != "rejected" {
		t.Errorf("a később változott változatnak kell maradnia: #120=%s #118=%s", byTok["tokc"].Status, byTok["toka"].Status)
	}
	if byTok["main1"].ID != 121 || byTok["sb2"].ID != 122 || byTok["sb1"].ID != 123 {
		t.Errorf("számozás: main1=%d sb1=%d sb2=%d", byTok["main1"].ID, byTok["sb1"].ID, byTok["sb2"].ID)
	}
	if m.NextID != 124 || m.PriceVer != 3 {
		t.Errorf("next_id=%d price_ver=%d", m.NextID, m.PriceVer)
	}
}

func TestMergeOtherFiles(t *testing.T) {
	// messages: a plain list, no token
	a := `[{"id":1,"at":"2026-12-14T10:00:00Z","name":"A","phone":"1","kind":"asztal"}]`
	b := `[{"id":1,"at":"2026-12-14T10:00:00Z","name":"A","phone":"1","kind":"asztal","done":true},{"id":2,"at":"2026-12-14T11:00:00Z","name":"B","phone":"2","kind":"egyeb"}]`
	out, added, ok := mergeRecords([]byte(a), []byte(b))
	if !ok || added != 1 || !strings.Contains(string(out), `"name": "B"`) {
		t.Fatalf("üzenetek: ok=%v added=%d %s", ok, added, out)
	}
	// advent: several lists in one object, one of them null here
	a = `{"codes":[{"code":"AAA","day":"2026-12-14","created":"2026-12-14T10:00:00Z"}],"opens":[],"winners":null}`
	b = `{"codes":[{"code":"BBB","day":"2026-12-14","created":"2026-12-14T11:00:00Z"}],"opens":[{"tel":"1","day":"2026-12-14","at":"2026-12-14T11:00:00Z"}],"winners":[{"tel":"1","name":"X","at":"2026-12-14T12:00:00Z"}]}`
	out, added, ok = mergeRecords([]byte(a), []byte(b))
	if !ok || added != 3 || !strings.Contains(string(out), "AAA") || !strings.Contains(string(out), "BBB") {
		t.Fatalf("advent: ok=%v added=%d %s", ok, added, out)
	}
	// settings: no records, the old rule decides
	if _, _, ok := mergeRecords([]byte(`{"jelszo":"x","ntfy":{"topic":"a"}}`), []byte(`{"jelszo":"y"}`)); ok {
		t.Error("a beállításokat nem szabad összefésülni")
	}
	if _, _, ok := mergeRecords([]byte(`{"x":1`), []byte(`{}`)); ok {
		t.Error("hibás JSON-t nem szabad összefésülni")
	}
}

type fakeCtl struct{ log []string }

func (f *fakeCtl) Stop(app string) error                         { f.log = append(f.log, "stop "+app); return nil }
func (f *fakeCtl) Start(app string) error                        { f.log = append(f.log, "start "+app); return nil }
func (f *fakeCtl) Running(string) (bool, error)                  { return false, nil }
func (f *fakeCtl) Endpoints() (map[int]string, map[string][]int) { return nil, nil }
func (f *fakeCtl) Networks() []*net.IPNet                        { return nil }

// The whole hand-back on the main server: the orders file changed on both machines.
func TestFailbackMergesOrders(t *testing.T) {
	dir := t.TempDir()
	oldApps, oldData := appsDir, dataDir
	appsDir, dataDir = filepath.Join(dir, "apps"), filepath.Join(dir, "tukor")
	defer func() { appsDir, dataDir = oldApps, oldData }()
	app := "vadvirag-rendelesek"
	os.MkdirAll(filepath.Join(appsDir, app, "data"), 0o700)
	os.MkdirAll(dataDir, 0o700)

	base := mustJSON(t, baseOrders())
	ours, theirs := baseOrders(), baseOrders()
	ours.Orders = append(ours.Orders, &order{ID: 121, Created: t0, Name: "Fő", Token: "m"})
	theirs.Orders = append(theirs.Orders, &order{ID: 121, Created: t0, Name: "Tartalék", Token: "s"})
	p := filepath.Join(appsDir, app, "data", "rendelesek.json")
	os.WriteFile(p, mustJSON(t, ours), 0o600)
	baseFile := filepath.Join(dir, "base.json")
	os.WriteFile(baseFile, base, 0o600)
	bfi, _ := os.Stat(baseFile)
	baseHash, _ := hashFile(baseFile, bfi)
	tb := mustJSON(t, theirs)
	tfile := filepath.Join(dir, "theirs.json")
	os.WriteFile(tfile, tb, 0o600)
	tfi, _ := os.Stat(tfile)
	theirHash, _ := hashFile(tfile, tfi)

	ctl := &fakeCtl{}
	node := &Node{cfg: Config{Role: "primary", Apps: map[string]string{app: "sync"}}, ctl: ctl,
		st: State{Writes: map[int64]int{time.Now().Unix() / 60: 3}}}
	rep, err := node.applyFailback(FailbackReq{FailoverAt: time.Now().Add(-time.Hour), Files: []FailbackFile{
		{App: app, Path: "rendelesek.json", Base: baseHash, Hash: theirHash, Mode: 0o600, Data: tb},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Merged != 1 || rep.MergedRecords != 1 {
		t.Fatalf("report: %+v", rep)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), `"Fő"`) || !strings.Contains(string(b), `"Tartalék"`) {
		t.Fatalf("mindkét rendelésnek meg kell lennie:\n%s", b)
	}
	if !strings.Contains(summary(rep), "összefésültem") {
		t.Errorf("összefoglaló: %s", summary(rep))
	}
	if conflictLevel(rep.Conflicts) == "bad" {
		t.Error("az összefésülés nem piros hiba")
	}
}
