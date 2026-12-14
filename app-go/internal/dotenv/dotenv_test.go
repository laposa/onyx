package dotenv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	in := `
# comment
ONYX_DB_HOST=localhost
export ONYX_DB_PORT=5432
QUOTED="a b \"c\""
SINGLE='x # not a comment'
TRAILING=value # comment
EMPTY=
=novalue
garbage
`
	got, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"ONYX_DB_HOST": "localhost",
		"ONYX_DB_PORT": "5432",
		"QUOTED":       `a b "c"`,
		"SINGLE":       "x # not a comment",
		"TRAILING":     "value",
		"EMPTY":        "",
	}
	if len(got) != len(want) {
		t.Errorf("got %d vars %v, want %d", len(got), got, len(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestLoadDoesNotOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("DOTENV_TEST_A=file\nDOTENV_TEST_B=file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOTENV_TEST_A", "env")
	t.Setenv("DOTENV_TEST_B", "")
	os.Unsetenv("DOTENV_TEST_B")
	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	if v := os.Getenv("DOTENV_TEST_A"); v != "env" {
		t.Errorf("DOTENV_TEST_A = %q, want env (not overridden)", v)
	}
	if v := os.Getenv("DOTENV_TEST_B"); v != "file" {
		t.Errorf("DOTENV_TEST_B = %q, want file", v)
	}
	if err := Load(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Errorf("missing file: %v", err)
	}
}
