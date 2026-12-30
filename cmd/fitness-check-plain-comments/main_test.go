package main

import (
	"strings"
	"testing"

	"github.com/may-journal/fitness-runner/go/check"
)

// line is one line of code.
const line = "let a = 1\n"

// says fails t unless the check says want of code, or passes it for "".
func says(t *testing.T, code, want string) {
	t.Helper()
	saysOf(t, "a.swift", code, want)
}

// saysOf is says for a file of any name.
func saysOf(t *testing.T, file, code, want string) {
	t.Helper()
	got := strings.Join(check.Judge(t, Rule, check.Repo(t, map[string]string{file: code})).Errors, "\n")
	if (got == "") != (want == "") || !strings.Contains(got, want) {
		t.Errorf("%s: want %q, got %q", file, want, got)
	}
}

// marks are what opens and closes a comment, by a file of each language. The
// comments package reads the first row.
var marks = map[string][2]string{
	"a.swift": {"//"}, "a.go": {"//"}, "a.ts": {"//"}, "a.jsx": {"//"}, "a.java": {"//"}, "a.kt": {"//"}, "a.rs": {"//"}, "a.sh": {"#"},
	"a.c": {"//"}, "a.cpp": {"/*", "*/"}, "a.m": {"//"}, "a.cs": {"//"}, "a.php": {"//"}, "a.scss": {"//"}, "a.css": {"/*", "*/"},
	"a.py": {"#"}, "a.rb": {"#"}, "a.sql": {"--"}, "a.lua": {"--"},
}

// comment is text as a comment of file's language, on its own line.
func comment(file, text string) string {
	return strings.TrimSpace(marks[file][0]+" "+text+" "+marks[file][1]) + "\n"
}

func Test0001_1(t *testing.T) {
	code := strings.Repeat(line, 8)
	t.Run("0001.1.1 an issue number", func(t *testing.T) {
		says(t, code+"// Redraws less (#95).\n", "a.swift:9: cites #95")
		says(t, code+"/* Why:\n see #7 */\n", "a.swift:9: cites #7")
		for file := range marks {
			saysOf(t, file, code+comment(file, "Redraws less (#95)."), file+":9: cites #95")
		}
		saysOf(t, "a.yml", "a: 1 # Redraws less (#95).\n", "a.yml:1: cites #95")
		saysOf(t, "run", "#!/bin/sh\n# Redraws less (#95).\necho\n", "run:2: cites #95")
	})
	t.Run("0001.1.2 a decision and a number in a string or backticks", func(t *testing.T) {
		says(t, code+"// In place (ADR #298).\n", "")
		for file := range marks {
			saysOf(t, file, code+"let link = \"https://a.com/#95\"\n", "")
		}
		saysOf(t, "a.py", code+"x = '''\n# see #95\n'''\n", "")
		says(t, code+"// Finds each `#12` in the text.\n", "")
		says(t, code+"// Finds each `#12` in the text (#95).\n", "cites #95")
	})
}

func Test0001_2(t *testing.T) {
	five := strings.Repeat("// a\n", 5)
	t.Run("0001.2.1 over a quarter and just a quarter", func(t *testing.T) {
		says(t, five+strings.Repeat(line, 14), "keep 4")
		says(t, five+strings.Repeat(line, 15), "")
		says(t, strings.Repeat("let a = 1 // a\n", 9), "")
		for file := range marks {
			saysOf(t, file, line+strings.Repeat(comment(file, "a"), 5), "5 of its 6 lines are comments")
		}
	})
	t.Run("0001.2.2 four in a short file, a settings file and a Go package comment", func(t *testing.T) {
		says(t, strings.Repeat("// a\n", 4)+line, "")
		saysOf(t, "a.yml", strings.Repeat("# a\n", 9)+"a: 1\n", "")
		saysOf(t, "doc.go", strings.Repeat("// a\n", 9)+"package a\n", "")
		saysOf(t, "a.go", "package a\n\n"+strings.Repeat("// a\n", 9)+"var a = 1\n", "9 of its 12 lines are comments")
	})
}
