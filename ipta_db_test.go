package main

import (
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/DATA-DOG/go-sqlmock.v1"
)

/*
	Db_Type            string
	Db_Name            string
	Db_Host            string
	Db_User            string
	Db_Pass            string
	Db_Table           string
	Db_Sqlite_Filename string
*/

func make_cfg() *IPTAConfig {
	return &IPTAConfig{Main: Main{
		Db_Type:            "sqlite3",
		Db_Name:            "ipta",
		Db_Host:            "localhost",
		Db_User:            "user",
		Db_Pass:            "******",
		Db_Table:           "logs",
		Db_Sqlite_Filename: "test.db",
	}}
}

/*
	action string
	inIf   string
	outIf  string
	mac    string
	src    string
	dst    string
	proto  string
	spt    string
	dpt    string
	date   time.Time
*/

func TestAdd_items(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()
	cfg := make_cfg()
	var items [2]FWItem

	items[0] = FWItem{action: "", inIf: "", outIf: "", mac: ""}
	add_item(*cfg, db, items[0])

	//	if res != "1" {
	//		t.Errorf("get_tokendata returned %s extected 1")
	//	}
}

func TestIpToUint32(t *testing.T) {
	v, err := ipToUint32("11.22.222.111")
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if v != 186048111 {
		t.Errorf("ipToUint32 returned %d, expected 186048111", v)
	}
	if _, err := ipToUint32("not-an-ip"); err == nil {
		t.Error("expected an error for an invalid IPv4 address")
	}
}

// TestSqliteRoundtrip exercises the real sqlite3 driver end to end:
// create the database file and table, insert one parsed item, read it back.
func TestSqliteRoundtrip(t *testing.T) {
	cfg := make_cfg()
	cfg.Main.Db_Sqlite_Filename = filepath.Join(t.TempDir(), "test.db")

	create_db(*cfg)
	create_table(*cfg)

	db := open_db(*cfg)
	defer db.Close()

	item := FWItem{
		action: "CBLK",
		inIf:   "eth0",
		outIf:  "",
		mac:    "02:00:00:00:00:00:00:00:00:21:29:40:08:00",
		src:    "11.22.222.111",
		dst:    "111.222.22.222",
		proto:  "TCP",
		spt:    "55844",
		dpt:    "445",
		date:   time.Date(2024, time.May, 4, 6, 35, 8, 0, time.UTC),
	}
	add_item(*cfg, db, item)

	var count int
	var srcIP, dstIP uint32
	var action, ts string
	err := db.QueryRow(`SELECT COUNT(*), src_ip, dst_ip, action, timestamp FROM `+cfg.Main.Db_Table).
		Scan(&count, &srcIP, &dstIP, &action, &ts)
	if err != nil {
		t.Fatalf("select failed: %s", err)
	}
	if count != 1 {
		t.Errorf("expected 1 row, got %d", count)
	}
	if srcIP != 186048111 {
		t.Errorf("src_ip = %d, expected 186048111 (11.22.222.111)", srcIP)
	}
	if dstIP != 1876825822 {
		t.Errorf("dst_ip = %d, expected 1876825822 (111.222.22.222)", dstIP)
	}
	if action != "CBLK" {
		t.Errorf("action = %q, expected CBLK", action)
	}
	if ts != "2024-05-04 06:35:08" {
		t.Errorf("timestamp = %q, expected 2024-05-04 06:35:08", ts)
	}
}
