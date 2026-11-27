// Package dotenv — a minimal .env file loader.
//
// Why it exists when godotenv is available: the project needs EXACTLY ONE file
// format and zero dependencies beyond the standard library. Plus one behaviour
// that most loaders do not have by default:
//
//   - An ALREADY SET environment wins over the file. An exported key must
//     override a stale .env, not the other way round. Otherwise the model
//     cannot be overridden on CI with a single `MODEL=... go run ./cmd/eval`.
//
//   - The binary reads the file itself, not the shell. `source .env` sets a
//     SHELL variable, not an environment one, so a child process never sees
//     it — a trap everyone steps on, twice.
//
// The supported format is minimal but covers everything needed:
// `KEY=value`, `export KEY=value`, single and double quotes, comments
// starting with `#`, blank lines. Everything else is silently skipped.
package dotenv

import (
	"bufio"
	"os"
	"strings"
)

// Load picks up the .env at the given path. A missing file is NOT an error:
// a tool without a key must work offline rather than crash.
//
// Variables already present in the environment are not overwritten (see the
// package comment).
func Load(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // no file — that is the norm, not an error
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, value, ok := ParseLine(sc.Text())
		if !ok {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, value)
	}
}

// ParseLine parses one line of the file. It understands the form with and
// without export, quotes and comments; everything else comes back as "not a
// setting line".
func ParseLine(line string) (key, value string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	line = strings.TrimPrefix(line, "export ")
	key, value, found := strings.Cut(line, "=")
	if !found {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'') {
			value = value[1 : len(value)-1]
		}
	}
	if key == "" {
		return "", "", false
	}
	return key, value, true
}
