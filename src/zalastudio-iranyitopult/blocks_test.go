package main

import (
	"os"
	"testing"
)

func TestBlockLead(t *testing.T) {
	dataDir, _ = os.MkdirTemp("", "zs-blocks-")
	defer os.RemoveAll(dataDir)
	spam := &Lead{ID: "1", Status: "uj", Source: "tervezo", Name: "Spam", Phone: "+36 30 123 4567", Client: "0123456789abcdef"}
	again := &Lead{ID: "2", Status: "uj", Source: "urlap", Name: "Spam 2", Phone: "06301234567"}
	sameIPButWorkedOn := &Lead{ID: "3", Status: "hivtam", Source: "urlap", Name: "Valódi", Client: "0123456789abcdef"}
	paid := &Lead{ID: "4", Status: "uj", Source: "urlap", Name: "Fizetett", Phone: "06301234567", Pay: &Payment{}}
	other := &Lead{ID: "5", Status: "uj", Source: "urlap", Name: "Más", Phone: "06205551234"}
	leads = []*Lead{spam, again, sameIPButWorkedOn, paid, other}

	mu.Lock()
	n, label := blockLead(spam)
	mu.Unlock()
	addBlocks(keysOf(spam), label)
	if n != 2 || len(leads) != 3 {
		t.Fatalf("removed %d, %d left; want 2 removed, 3 left", n, len(leads))
	}
	for _, l := range leads {
		if l == spam || l == again {
			t.Fatal("the sender's new requests must go")
		}
	}
	site := blocksForSite()
	if len(site) != 2 { // tel + client
		t.Fatalf("want 2 block entries for the website, got %d: %v", len(site), site)
	}
	rows := blockList()
	if len(rows) != 1 || rows[0].Tel != "301234567" {
		t.Fatalf("settings list: %+v", rows)
	}
	if !unblock(rows[0].Label) || len(blocksForSite()) != 0 {
		t.Fatal("unblock did not clear the entries")
	}
	if guestHash("0123456789ABCDEF") == "" || guestHash("<script>") != "" {
		t.Fatal("guestHash must accept only short hex hashes")
	}
}
