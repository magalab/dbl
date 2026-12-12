package app

import (
	"errors"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui/editor"
	"github.com/magalab/dbl/internal/connection"
)

type sqlStatementSpan struct {
	Text  string
	Start int
	End   int
}

// splitSQLStatements splits a SQL script into non-empty statements while
// respecting string literals, quoted identifiers, dollar-quoted strings, and comments.
func splitSQLStatements(sql string) []sqlStatementSpan {
	var spans []sqlStatementSpan
	n := len(sql)
	stmtStart := 0
	i := 0
	for i < n {
		ch := sql[i]
		switch {
		case ch == '-' && i+1 < n && sql[i+1] == '-':
			i += 2
			for i < n && sql[i] != '\n' {
				i++
			}
		case ch == '/' && i+1 < n && sql[i+1] == '*':
			i += 2
			depth := 1
			for i < n && depth > 0 {
				if i+1 < n && sql[i] == '/' && sql[i+1] == '*' {
					depth++
					i += 2
				} else if i+1 < n && sql[i] == '*' && sql[i+1] == '/' {
					depth--
					i += 2
				} else {
					i++
				}
			}
		case ch == '\'' || ch == '"' || ch == '`':
			quote := ch
			i++
			for i < n {
				if sql[i] == '\\' && quote == '\'' && i+1 < n {
					i += 2
					continue
				}
				if sql[i] == quote {
					if i+1 < n && sql[i+1] == quote {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
		case ch == '$':
			if tag, ok := matchDollarTag(sql[i:]); ok {
				i += len(tag)
				if end := strings.Index(sql[i:], tag); end >= 0 {
					i += end + len(tag)
				} else {
					i = n
				}
			} else {
				i++
			}
		case ch == ';':
			appendSQLSpan(&spans, sql, stmtStart, i)
			i++
			stmtStart = i
		default:
			i++
		}
	}
	if stmtStart < n {
		appendSQLSpan(&spans, sql, stmtStart, n)
	}
	return spans
}

func matchDollarTag(rest string) (string, bool) {
	if len(rest) < 2 || rest[0] != '$' {
		return "", false
	}
	for j := 1; j < len(rest); j++ {
		c := rest[j]
		if c == '$' {
			return rest[:j+1], true
		}
		if !(c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (j > 1 && c >= '0' && c <= '9')) {
			return "", false
		}
	}
	return "", false
}

func appendSQLSpan(spans *[]sqlStatementSpan, sql string, start, end int) {
	raw := sql[start:end]
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || isCommentOnlySQL(trimmed) {
		return
	}
	leading := strings.IndexFunc(raw, func(r rune) bool { return !unicode.IsSpace(r) })
	trailing := strings.LastIndexFunc(raw, func(r rune) bool { return !unicode.IsSpace(r) })
	if leading < 0 || trailing < 0 {
		return
	}
	*spans = append(*spans, sqlStatementSpan{
		Text:  trimmed,
		Start: start + leading,
		End:   start + trailing + 1,
	})
}

func isCommentOnlySQL(s string) bool {
	rest := strings.TrimSpace(s)
	for len(rest) > 0 {
		switch {
		case strings.HasPrefix(rest, "--"):
			if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
				rest = strings.TrimSpace(rest[nl+1:])
			} else {
				return true
			}
		case strings.HasPrefix(rest, "/*"):
			if end := strings.Index(rest[2:], "*/"); end >= 0 {
				rest = strings.TrimSpace(rest[end+4:])
			} else {
				return true
			}
		default:
			return false
		}
	}
	return true
}

func statementAtCursor(sql string, byteOffset int) string {
	spans := splitSQLStatements(sql)
	if len(spans) == 0 {
		return ""
	}
	if byteOffset < 0 {
		byteOffset = 0
	}
	if byteOffset > len(sql) {
		byteOffset = len(sql)
	}
	for _, span := range spans {
		if byteOffset >= span.Start && byteOffset <= span.End {
			return span.Text
		}
	}
	// Cursor is between statements or after a semicolon: prefer the nearest preceding statement.
	for i := len(spans) - 1; i >= 0; i-- {
		if byteOffset >= spans[i].End {
			return spans[i].Text
		}
	}
	return spans[0].Text
}

func selectedOrFullSQL(state *editor.State) (string, bool) {
	if state == nil || state.Buffer == nil {
		return "", false
	}
	if selected := strings.TrimSpace(state.SelectedText()); selected != "" {
		return selected, true
	}
	return strings.TrimSpace(state.Buffer.String()), false
}

func explainStatementForDriver(driver connection.Driver, statement string) (string, error) {
	spans := splitSQLStatements(statement)
	if len(spans) == 0 {
		return "", errors.New("SQL 语句为空。")
	}
	target := spans[0].Text
	upper := strings.ToUpper(strings.TrimSpace(target))
	if strings.HasPrefix(upper, "EXPLAIN ") || upper == "EXPLAIN" {
		return target, nil
	}
	switch driver {
	case connection.DriverPostgreSQL:
		return "EXPLAIN (FORMAT TEXT) " + target, nil
	case connection.DriverMySQL:
		return "EXPLAIN " + target, nil
	default:
		return "EXPLAIN QUERY PLAN " + target, nil
	}
}

func sqlBatchRiskSummary(statement string, spans []sqlStatementSpan) string {
	if len(spans) <= 1 {
		return sqlRiskSummary(statement)
	}
	rank := func(summary string) int {
		switch {
		case summary == "结构或维护类":
			return 4
		case summary == "数据修改类":
			return 3
		case strings.HasPrefix(summary, "未知"):
			return 2
		default:
			return 1
		}
	}
	best := sqlRiskSummary(spans[0].Text)
	bestRank := rank(best)
	for _, span := range spans[1:] {
		candidate := sqlRiskSummary(span.Text)
		if r := rank(candidate); r > bestRank {
			best = candidate
			bestRank = r
		}
	}
	return best
}
