package app

import (
	"testing"

	"github.com/magalab/dbl/internal/connection"
)

func TestSplitSQLStatements(t *testing.T) {
	script := `
-- leading comment
SELECT 'a;b' AS text_val;
/* block ; comment */
INSERT INTO items(name) VALUES ("semi;colon");
SELECT $$dollar;quoted$$;
-- trailing comment only
`
	spans := splitSQLStatements(script)
	if len(spans) != 3 {
		t.Fatalf("len(spans) = %d, want 3: %#v", len(spans), spans)
	}
	if spans[0].Text != "-- leading comment\nSELECT 'a;b' AS text_val" {
		t.Errorf("span[0] = %q", spans[0].Text)
	}
	if spans[1].Text != "/* block ; comment */\nINSERT INTO items(name) VALUES (\"semi;colon\")" {
		t.Errorf("span[1] = %q", spans[1].Text)
	}
	if spans[2].Text != "SELECT $$dollar;quoted$$" {
		t.Errorf("span[2] = %q", spans[2].Text)
	}
}

func TestStatementAtCursor(t *testing.T) {
	script := "SELECT 1;\nSELECT 2;\nSELECT 3;"
	if got := statementAtCursor(script, 3); got != "SELECT 1" {
		t.Errorf("offset 3 = %q, want SELECT 1", got)
	}
	if got := statementAtCursor(script, 14); got != "SELECT 2" {
		t.Errorf("offset 14 = %q, want SELECT 2", got)
	}
	if got := statementAtCursor(script, len(script)); got != "SELECT 3" {
		t.Errorf("end offset = %q, want SELECT 3", got)
	}
}

func TestExplainStatementForDriver(t *testing.T) {
	tests := []struct {
		driver connection.Driver
		input  string
		want   string
	}{
		{connection.DriverSQLite, "SELECT 1;", "EXPLAIN QUERY PLAN SELECT 1"},
		{connection.DriverPostgreSQL, "SELECT * FROM users;", "EXPLAIN (FORMAT TEXT) SELECT * FROM users"},
		{connection.DriverMySQL, "SELECT * FROM users;", "EXPLAIN SELECT * FROM users"},
		{connection.DriverSQLite, "EXPLAIN QUERY PLAN SELECT 1;", "EXPLAIN QUERY PLAN SELECT 1"},
	}
	for _, tc := range tests {
		got, err := explainStatementForDriver(tc.driver, tc.input)
		if err != nil {
			t.Fatalf("explainStatementForDriver(%s, %q) error: %v", tc.driver, tc.input, err)
		}
		if got != tc.want {
			t.Errorf("explainStatementForDriver(%s, %q) = %q, want %q", tc.driver, tc.input, got, tc.want)
		}
	}
}

func TestSQLBatchRiskSummaryEscalatesHighestRisk(t *testing.T) {
	script := "SELECT 1; DROP TABLE users;"
	spans := splitSQLStatements(script)
	if got := sqlBatchRiskSummary(script, spans); got != "结构或维护类" {
		t.Fatalf("sqlBatchRiskSummary(%q) = %q, want 结构或维护类", script, got)
	}
}
