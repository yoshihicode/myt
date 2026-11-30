package core

import (
	"reflect"
	"testing"
)

func TestGenQueries(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"single", "SELECT 1", []string{"SELECT 1"}},
		{"multiple", "SELECT 1; SELECT 2;", []string{"SELECT 1", "SELECT 2"}},
		{"empty statements", " ; ;SELECT 1;; ", []string{"SELECT 1"}},
		{"semicolon in single quotes", "SELECT ';' AS a; SELECT 2", []string{"SELECT ';' AS a", "SELECT 2"}},
		{"semicolon in double quotes", `SELECT ";"`, []string{`SELECT ";"`}},
		{"semicolon in backticks", "SELECT `a;b` FROM t", []string{"SELECT `a;b` FROM t"}},
		{"backslash escaped quote", `SELECT 'it\'s; ok'; SELECT 2`, []string{`SELECT 'it\'s; ok'`, "SELECT 2"}},
		{"doubled quote", "SELECT 'it''s; ok'; SELECT 2", []string{"SELECT 'it''s; ok'", "SELECT 2"}},
		{"hash in string", "SELECT '#1'", []string{"SELECT '#1'"}},
		{"dashes in string", "SELECT '-- x'", []string{"SELECT '-- x'"}},
		{"block comment in string", "SELECT '/* x */'", []string{"SELECT '/* x */'"}},
		{"line comment", "SELECT 1 -- c; SELECT 9\n;SELECT 2", []string{"SELECT 1", "SELECT 2"}},
		{"hash comment", "# c;\nSELECT 1", []string{"SELECT 1"}},
		{"block comment", "SELECT /* ; */ 1", []string{"SELECT   1"}},
		{"block comment between tokens", "SELECT/**/1", []string{"SELECT 1"}},
		{"double minus is not a comment", "SELECT 1--1", []string{"SELECT 1--1"}},
		{"comment only", "-- nothing\n/* here */", []string{}},
		{"multibyte", "SELECT 'あ;い' FROM 二バイト; SELECT 2", []string{"SELECT 'あ;い' FROM 二バイト", "SELECT 2"}},
		{
			"generated rollback sql",
			"SELECT CONCAT('UPDATE t\\n', GROUP_CONCAT(QUOTE(s.`key`) SEPARATOR ', '), ');') AS rollback_sql\nFROM settings s;",
			[]string{"SELECT CONCAT('UPDATE t\\n', GROUP_CONCAT(QUOTE(s.`key`) SEPARATOR ', '), ');') AS rollback_sql\nFROM settings s"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenQueries(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GenQueries(%q)\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCleanQueryKeepsSemicolons(t *testing.T) {
	in := "SELECT ';' -- c\n"
	if got, want := cleanQuery(in), "SELECT ';'"; got != want {
		t.Errorf("cleanQuery(%q) = %q, want %q", in, got, want)
	}
}
