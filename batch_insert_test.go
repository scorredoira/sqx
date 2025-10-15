package sqx

import (
	"testing"
)

func TestBatchInsert(t *testing.T) {
	// Test basic batch insert
	q, err := Parse("INSERT INTO users (id, name) VALUES (1, 'alice'), (2, 'bob'), (3, 'charlie')")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name) VALUES (1, \"alice\"), (2, \"bob\"), (3, \"charlie\")"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestBatchInsertSQLite(t *testing.T) {
	// Test batch insert for SQLite
	q, err := Parse("INSERT INTO users (id, name) VALUES (1, 'alice'), (2, 'bob')")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "sqlite3")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name) VALUES (1, \"alice\"), (2, \"bob\")"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestOnDuplicateKeyUpdateMySQL(t *testing.T) {
	// Test ON DUPLICATE KEY UPDATE with explicit columns
	q, err := Parse("INSERT INTO users (id, name, email) VALUES (1, 'alice', 'alice@example.com') ON DUPLICATE KEY UPDATE name = 'alice_updated', email = VALUES(email)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name, email) VALUES (1, \"alice\", \"alice@example.com\") ON DUPLICATE KEY UPDATE name = \"alice_updated\", email = VALUES(email)"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestOnDuplicateKeyUpdateSQLite(t *testing.T) {
	// Test ON DUPLICATE KEY UPDATE converted to SQLite UPSERT
	q, err := Parse("INSERT INTO users (id, name) VALUES (1, 'alice') ON DUPLICATE KEY UPDATE name = 'alice_updated'")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "sqlite3")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name) VALUES (1, \"alice\") ON CONFLICT(id) DO UPDATE SET name = \"alice_updated\""
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestBatchInsertOnDuplicateKeyUpdate(t *testing.T) {
	// Test batch insert with ON DUPLICATE KEY UPDATE
	q, err := Parse("INSERT INTO users (id, name, email) VALUES (1, 'alice', 'alice@example.com'), (2, 'bob', 'bob@example.com') ON DUPLICATE KEY UPDATE name = VALUES(name), email = VALUES(email)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name, email) VALUES (1, \"alice\", \"alice@example.com\"), (2, \"bob\", \"bob@example.com\") ON DUPLICATE KEY UPDATE name = VALUES(name), email = VALUES(email)"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestBatchInsertOnDuplicateKeyUpdateSQLite(t *testing.T) {
	// Test batch insert with ON DUPLICATE KEY UPDATE for SQLite
	q, err := Parse("INSERT INTO users (id, name) VALUES (1, 'alice'), (2, 'bob') ON DUPLICATE KEY UPDATE name = VALUES(name)")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "sqlite3")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name) VALUES (1, \"alice\"), (2, \"bob\") ON CONFLICT(id) DO UPDATE SET name = excluded.name"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestInsertIgnoreWithBatch(t *testing.T) {
	// Test INSERT IGNORE with batch values
	q, err := Parse("INSERT IGNORE INTO users (id, name) VALUES (1, 'alice'), (2, 'bob')")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT IGNORE INTO users (id, name) VALUES (1, \"alice\"), (2, \"bob\")"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestInsertIgnoreWithBatchSQLite(t *testing.T) {
	// Test INSERT IGNORE with batch values for SQLite
	q, err := Parse("INSERT IGNORE INTO users (id, name) VALUES (1, 'alice'), (2, 'bob')")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "sqlite3")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT OR IGNORE INTO users (id, name) VALUES (1, \"alice\"), (2, \"bob\")"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestOnDuplicateKeyUpdateFallback(t *testing.T) {
	// Test ON DUPLICATE KEY UPDATE without explicit update columns (fallback to VALUES)
	q, err := Parse("INSERT INTO users (id, name) VALUES (1, 'alice') ON DUPLICATE KEY UPDATE")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name) VALUES (1, \"alice\") ON DUPLICATE KEY UPDATE id = VALUES(id), name = VALUES(name)"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestOnDuplicateKeyUpdateFallbackSQLite(t *testing.T) {
	// Test ON DUPLICATE KEY UPDATE without explicit update columns for SQLite
	q, err := Parse("INSERT INTO users (id, name) VALUES (1, 'alice') ON DUPLICATE KEY UPDATE")
	if err != nil {
		t.Fatal(err)
	}

	s, _, err := toSQL(false, q, "", "sqlite3")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name) VALUES (1, \"alice\") ON CONFLICT(id) DO UPDATE SET id = excluded.id, name = excluded.name"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}
}

func TestComplexBatchInsertWithParameters(t *testing.T) {
	// Test batch insert with parameters
	q, err := Parse("INSERT INTO users (id, name, age) VALUES (?, ?, ?), (?, ?, ?)", 1, "alice", 25, 2, "bob", 30)
	if err != nil {
		t.Fatal(err)
	}

	s, params, err := toSQL(false, q, "", "mysql")
	if err != nil {
		t.Fatal(err)
	}

	expected := "INSERT INTO users (id, name, age) VALUES (?, ?, ?), (?, ?, ?)"
	if s != expected {
		t.Fatalf("Expected: %s\nGot: %s", expected, s)
	}

	if len(params) != 6 {
		t.Fatalf("Expected 6 parameters, got %d", len(params))
	}
}