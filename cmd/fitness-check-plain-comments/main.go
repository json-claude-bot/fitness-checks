package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/may-journal/fitness-checks/internal/match"
	"github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/check"
	"github.com/may-journal/fitness-runner/go/pkg/checkkit"
	"github.com/may-journal/fitness-runner/go/pkg/comments"
	"github.com/may-journal/fitness-runner/go/pkg/par"
	"github.com/may-journal/fitness-runner/go/pkg/walkfs"
)

// Rule is the check. A number sends the reader to GitHub for the reason the
// comment should give, but an ADR lives in its issue.
var Rule = check.Check{Files: sources, Run: run}

// sources matches each file that may hold code, such as a script with no
// extension.
var sources = comments.FilesPattern() + "|" + match.Exts(otherExts()...) + "|" + match.NoExt()

func main() {
	program.Main(docSource, checkkit.Check{
		Describe: checkkit.Describe{Name: "plain-comments", Scope: checkkit.ScopeFiles, Files: Rule.Files},
		Run: func(root string, args []string) (checkkit.Result, error) {
			return Rule.Run(&check.Context{Root: root, Args: args, Changed: checkkit.ChangedFiles()})
		},
	})
}

const (
	// maxPercent is the most lines of a file, in percent, that may be comments.
	maxPercent = 25
	// freeLines is how many lines of comments any file may hold.
	freeLines = 4
)

// issues finds each issue number, with the ADR that may stand before it.
var issues = regexp.MustCompile(`(ADR )?(#\d+)\b`)

// quoted is text in backticks, where a number is an example.
var quoted = regexp.MustCompile("`[^`]*`")

// settings are the languages whose files are lists of settings, where most
// lines may need a reason. Only their issue numbers are judged.
var settings = []string{"yaml", "xml", "config", "ini"}

// judged is what the check found in one file, or that it holds no code.
type judged struct {
	found []check.Finding
	code  bool
	err   error
}

// run judges each source file the run is scoped to, side by side.
func run(ctx *check.Context) (check.Result, error) {
	source := regexp.MustCompile(sources)
	files := slices.DeleteFunc(ctx.InScope(ctx.Files()), func(file string) bool { return !source.MatchString(file) })
	files = walkfs.WithoutGenerated(ctx.Root, files)
	var found []check.Finding
	read := 0
	for _, j := range par.Map(len(files), 0, func(i int) judged { return judge(ctx, files[i]) }) {
		if j.err != nil {
			return check.Result{}, j.err
		}
		if j.code {
			read++
		}
		found = append(found, j.found...)
	}
	return check.Found(read, found...), nil
}

// judge reads one file and applies both rules to its comments.
func judge(ctx *check.Context, file string) judged {
	text, err := ctx.Read(file)
	if err != nil {
		return judged{err: err}
	}
	lang, blocks := commentsOf(file, text)
	if lang == "" {
		return judged{}
	}
	found := cited(file, blocks)
	if !slices.Contains(settings, lang) {
		found = append(found, crowded(file, text, blocks)...)
	}
	return judged{found: found, code: true}
}

// cited names each issue number in a comment, on the line the comment starts.
func cited(file string, blocks []comments.Block) []check.Finding {
	var found []check.Finding
	for _, b := range blocks {
		for _, m := range issues.FindAllStringSubmatch(quoted.ReplaceAllString(b.Text, ""), -1) {
			if m[1] == "" {
				found = append(found, check.Finding{File: file, Line: b.Line, Rule: "plain-comments", Message: "cites " + m[2], Fix: "say why in words and drop the number"})
			}
		}
	}
	return found
}

// crowded is a finding when comments fill too many of the file's lines. One
// after code takes no line of its own.
func crowded(file, text string, blocks []comments.Block) []check.Finding {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	filled := 0
	for _, b := range blocks {
		if b.Kind == comments.Doc && !manual(b, lines) {
			filled += b.End - b.Line + 1
		}
	}
	most := max(len(lines)*maxPercent/100, freeLines)
	if filled <= most {
		return nil
	}
	return []check.Finding{{File: file, Line: 1, Rule: "plain-comments", Message: fmt.Sprintf("%d of its %d lines are comments", filled, len(lines)), Fix: fmt.Sprintf("keep %d, the ones that say what the code can't", most)}}
}

// manual reports a Go package's comment, which is its page in go doc.
func manual(b comments.Block, lines []string) bool {
	return b.Lang == "go" && b.End < len(lines) && strings.HasPrefix(lines[b.End], "package ")
}
