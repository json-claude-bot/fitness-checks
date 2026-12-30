package main

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-runner/go/pkg/comments"
)

// Each pattern finds strings and comments, so a mark in a string is no
// comment. Group 1 is the comment.
var (
	// slashes is C and the languages that comment as it does.
	slashes = regexp.MustCompile(`"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|(//[^\n]*|/\*[\s\S]*?\*/)`)
	// stars is CSS, where // is part of an address.
	stars = regexp.MustCompile(`"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|(/\*[\s\S]*?\*/)`)
	// hashes is Python and the languages that comment as it does.
	hashes = regexp.MustCompile(`"""[\s\S]*?"""|'''[\s\S]*?'''|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|(#[^\n]*)`)
	// dashes is SQL and Lua.
	dashes = regexp.MustCompile(`"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|(--[^\n]*)`)
)

// others are the languages the comments package does not read.
var others = map[string]*regexp.Regexp{
	".c": slashes, ".h": slashes, ".cc": slashes, ".cpp": slashes, ".hpp": slashes, ".m": slashes, ".mm": slashes,
	".cs": slashes, ".dart": slashes, ".scala": slashes, ".php": slashes, ".scss": slashes, ".less": slashes,
	".css": stars, ".py": hashes, ".rb": hashes, ".pl": hashes, ".r": hashes, ".ex": hashes,
	".sql": dashes, ".lua": dashes,
}

// otherExts lists the extensions of others, in order.
func otherExts() []string {
	return slices.Sorted(maps.Keys(others))
}

// commentsOf is the file's language and its comments, or no language when the
// file holds no code.
func commentsOf(file, text string) (string, []comments.Block) {
	ext := path.Ext(file)
	if tokens, ok := others[ext]; ok {
		return ext, scan(tokens, text)
	}
	return comments.Lang(file, []byte(text)), comments.Source(file, []byte(text))
}

// shebang is a first line that names the program to run the file, which is no
// comment.
var shebang = regexp.MustCompile(`^#![^\n]*`)

// scan is each comment that tokens finds in text.
func scan(tokens *regexp.Regexp, text string) []comments.Block {
	text = shebang.ReplaceAllString(text, "")
	var blocks []comments.Block
	for _, at := range tokens.FindAllStringSubmatchIndex(text, -1) {
		if at[2] >= 0 {
			blocks = append(blocks, block(text, at[2], at[3]))
		}
	}
	return blocks
}

// block is the comment in text from byte from up to to.
func block(text string, from, to int) comments.Block {
	line := strings.Count(text[:from], "\n") + 1
	kind := comments.Doc
	if strings.TrimSpace(text[strings.LastIndex(text[:from], "\n")+1:from]) != "" {
		kind = comments.Inline
	}
	return comments.Block{Line: line, End: line + strings.Count(text[from:to], "\n"), Kind: kind, Text: text[from:to]}
}
