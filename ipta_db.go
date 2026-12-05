package main

import (
	"database/sql"
	"encoding/binary"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"net"
	"os"
)

// execer is satisfied by both *sql.DB and *sql.Tx, so add_item can be
// used both standalone and inside a transaction during bulk imports.
type execer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}

// sqlite_dsn returns the database file to use for the sqlite3 backend,
// falling back to <db_name>.db when no explicit filename is configured.
func sqlite_dsn(cfg IPTAConfig) string {
	if cfg.Main.Db_Sqlite_Filename != "" {
		return cfg.Main.Db_Sqlite_Filename
	}
	return cfg.Main.Db_Name + ".db"
}

func open_db(cfg IPTAConfig) *sql.DB {
	var dsn string
	if cfg.Main.Db_Type == "sqlite3" {
		dsn = sqlite_dsn(cfg)
	} else {
		host := cfg.Main.Db_Host
		if host == "" {
			host = "127.0.0.1:3306"
		}
		dsn = fmt.Sprintf(`%s:%s@tcp(%s)/%s`, cfg.Main.Db_User, cfg.Main.Db_Pass, host, cfg.Main.Db_Name)
	}
	db, err := sql.Open(cfg.Main.Db_Type, dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("unable to open database: %s\n", err)
	}
	return db
}

// create_db makes sure the database itself exists. For sqlite3 that means
// creating/opening the database file; for mysql it stays a no-op since the
// database and user privileges have to be created on the server manually.
func create_db(cfg IPTAConfig) {
	if cfg.Main.Db_Type != "sqlite3" {
		return
	}
	db, err := sql.Open("sqlite3", sqlite_dsn(cfg))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("unable to create sqlite database file: %s\n", err)
	}
}

func create_table(cfg IPTAConfig) {

	db := open_db(cfg)
	defer db.Close()

	var sqlStmt string
	if cfg.Main.Db_Type == "sqlite3" {
		sqlStmt = fmt.Sprintf(`
	CREATE TABLE IF NOT EXISTS %s (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		if_in TEXT DEFAULT NULL,
		if_out TEXT DEFAULT NULL,
		src_ip INTEGER DEFAULT NULL,
		src_prt INTEGER DEFAULT NULL,
		dst_ip INTEGER DEFAULT NULL,
		dst_prt INTEGER DEFAULT NULL,
		proto TEXT DEFAULT NULL,
		action TEXT DEFAULT NULL,
		mac TEXT DEFAULT NULL);`, cfg.Main.Db_Table)
	} else {
		sqlStmt = fmt.Sprintf(`
	CREATE TABLE %s (
		id int(11) PRIMARY KEY NOT NULL AUTO_INCREMENT,
		timestamp timestamp NOT NULL DEFAULT '0000-00-00 00:00:00',
		if_in varchar(10) DEFAULT NULL,
		if_out varchar(10) DEFAULT NULL,
		src_ip int(10) unsigned DEFAULT NULL,
		src_prt int(10) unsigned DEFAULT NULL,
		dst_ip int(10) unsigned  DEFAULT NULL,
		dst_prt int(10) unsigned DEFAULT NULL,
		proto varchar(10) DEFAULT NULL,
		action varchar(10) DEFAULT NULL,
		mac varchar(40) DEFAULT NULL);`, cfg.Main.Db_Table)
	}
	_, err := db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		os.Exit(1)
	}
}

func delete_table(cfg IPTAConfig) {
	db := open_db(cfg)
	defer db.Close()
	sqlStmt := fmt.Sprintf(`
	DROP TABLE %s;`, cfg.Main.Db_Table)
	_, err := db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		os.Exit(1)
	}
}

func clear_db(cfg IPTAConfig) {
	db := open_db(cfg)
	defer db.Close()

	sqlStmt := fmt.Sprintf(`DELETE FROM %s;	`, cfg.Main.Db_Table)

	_, err := db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		os.Exit(1)
	}

}

// ipToUint32 converts a dotted IPv4 address to the uint32 value that
// MySQL's INET_ATON() produces, so sqlite can store the same integer.
func ipToUint32(ip string) (uint32, error) {
	parsed := net.ParseIP(ip).To4()
	if parsed == nil {
		return 0, fmt.Errorf("invalid IPv4 address %q", ip)
	}
	return binary.BigEndian.Uint32(parsed), nil
}

func add_item(cfg IPTAConfig, q execer, item FWItem) {
	ts := item.date.Format("2006-01-02 15:04:05")

	var sqlStmt string
	var args []interface{}
	if cfg.Main.Db_Type == "sqlite3" {
		srcIP, err := ipToUint32(item.src)
		if err != nil {
			log.Printf("skipping item, %s\n", err)
			return
		}
		dstIP, err := ipToUint32(item.dst)
		if err != nil {
			log.Printf("skipping item, %s\n", err)
			return
		}
		sqlStmt = fmt.Sprintf(`
	INSERT INTO %s (timestamp, if_in, if_out, src_ip, src_prt, dst_ip, dst_prt, proto, action, mac) VALUES
	( ?, ?, ?, ?, ?, ?, ?, ?, ?, ? )
	`, cfg.Main.Db_Table)
		args = []interface{}{ts, item.inIf, item.outIf, srcIP, item.spt, dstIP, item.dpt, item.proto, item.action, item.mac}
	} else {
		sqlStmt = fmt.Sprintf(`
	INSERT INTO %s (timestamp, if_in, if_out, src_ip, src_prt, dst_ip, dst_prt, proto, action, mac) VALUES
	( ?, ?, ?, INET_ATON(?), ?, INET_ATON(?), ?, ?, ?, ? )
	`, cfg.Main.Db_Table)
		args = []interface{}{ts, item.inIf, item.outIf, item.src, item.spt, item.dst, item.dpt, item.proto, item.action, item.mac}
	}

	_, err := q.Exec(sqlStmt, args...)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
	}
}
