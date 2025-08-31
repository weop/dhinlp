package database

import (
	"os"
	"testing"
)

func TestNew(t *testing.T) {
	config := Config{
		Driver:   "sqlite3",
		Source:   ":memory:",
		MaxConns: 10,
	}
	
	db, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()
	
	if db.conn == nil {
		t.Error("Database connection is nil")
	}
}

func TestMigrate(t *testing.T) {
	config := Config{
		Driver: "sqlite3",
		Source: ":memory:",
	}
	
	db, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()
	
	// Check if tables were created
	tables := []string{"radheef", "corpus", "ngrams", "stemming_rules", "stopwords"}
	
	for _, table := range tables {
		var count int
		query := "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?"
		err := db.conn.QueryRow(query, table).Scan(&count)
		if err != nil {
			t.Errorf("Failed to check table %s: %v", table, err)
		}
		if count != 1 {
			t.Errorf("Table %s was not created", table)
		}
	}
}

func TestDatabaseFile(t *testing.T) {
	tmpFile := "/tmp/test_dhivehi_nlp.db"
	defer os.Remove(tmpFile)
	
	config := Config{
		Driver: "sqlite3",
		Source: tmpFile,
	}
	
	db, err := New(config)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	
	if err := db.Close(); err != nil {
		t.Errorf("Failed to close database: %v", err)
	}
	
	// Check if file exists
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		t.Error("Database file was not created")
	}
}