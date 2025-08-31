package database

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

type Config struct {
	Driver   string
	Source   string
	MaxConns int
}

func New(config Config) (*DB, error) {
	conn, err := sql.Open(config.Driver, config.Source)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if config.MaxConns > 0 {
		conn.SetMaxOpenConns(config.MaxConns)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}
	
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

func (db *DB) migrate() error {
	schema := `
-- Dictionary table (from radheef.mv)
CREATE TABLE IF NOT EXISTS radheef (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    word TEXT NOT NULL,
    definition TEXT NOT NULL,
    part_of_speech TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_radheef_word ON radheef(word);
CREATE INDEX IF NOT EXISTS idx_radheef_pos ON radheef(part_of_speech);
CREATE INDEX IF NOT EXISTS idx_radheef_word_pos ON radheef(word, part_of_speech);

-- Text corpus table
CREATE TABLE IF NOT EXISTS corpus (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    content TEXT NOT NULL,
    metadata TEXT,
    word_count INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_corpus_name ON corpus(name);
CREATE INDEX IF NOT EXISTS idx_corpus_word_count ON corpus(word_count);

-- N-gram models table
CREATE TABLE IF NOT EXISTS ngrams (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    model_name TEXT NOT NULL,
    n INTEGER NOT NULL,
    tokens TEXT NOT NULL,
    count INTEGER NOT NULL DEFAULT 1,
    probability REAL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ngrams_model ON ngrams(model_name);
CREATE INDEX IF NOT EXISTS idx_ngrams_n ON ngrams(n);
CREATE INDEX IF NOT EXISTS idx_ngrams_tokens ON ngrams(tokens);
CREATE INDEX IF NOT EXISTS idx_ngrams_model_n ON ngrams(model_name, n);

-- Stemming rules table
CREATE TABLE IF NOT EXISTS stemming_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    suffix TEXT NOT NULL,
    replacement TEXT NOT NULL DEFAULT '',
    priority INTEGER NOT NULL DEFAULT 0,
    active BOOLEAN NOT NULL DEFAULT 1,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_stemming_suffix ON stemming_rules(suffix);
CREATE INDEX IF NOT EXISTS idx_stemming_active ON stemming_rules(active);

-- Stopwords table
CREATE TABLE IF NOT EXISTS stopwords (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    word TEXT NOT NULL UNIQUE,
    part_of_speech TEXT,
    category TEXT,
    active BOOLEAN NOT NULL DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_stopwords_word ON stopwords(word);
CREATE INDEX IF NOT EXISTS idx_stopwords_active ON stopwords(active);
`

	_, err := db.conn.Exec(schema)
	return err
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) Conn() *sql.DB {
	return db.conn
}