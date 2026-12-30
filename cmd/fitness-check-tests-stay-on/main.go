// Command tests-stay-on fails while a Swift test is skipped, switched off,
// commented out or excused from failing.
//
// A test run passes when its tests were left out, so only reading the code
// shows it. To retire a test, delete it.
package main

import (
	"fmt"
	"regexp"
	"strings"

	sharedProgram "github.com/may-journal/fitness-checks/internal/program"
	"github.com/may-journal/fitness-runner/go/check"
)

// Rule is the check.
var Rule = check.Check{Files: `\.swift$`, Run: run}

func main() { sharedProgram.Main(docSource, Rule.Shared()) }

// way is one way to keep a test from failing, and what to call it.
type way struct {
	pattern *regexp.Regexp
	says    string
}

// ways are what Swift Testing and XCTest offer, then a test in a comment.
var ways = []way{
	{regexp.MustCompile(`@(?:Test|Suite)\([^{]*?\.(?:disabled|enabled)\(|\bwithKnownIssue\b|\bXCTSkip\w*|\bXCTExpectFailure\b|\bTest\.cancel\b`), "switched off"},
	{regexp.MustCompile(`(?m)^[ \t]*(?://|/?\*).*@Test\b`), "commented out"},
}

// run judges each Swift file the run is scoped to.
func run(ctx *check.Context) (check.Result, error) {
	files := ctx.InScope(ctx.Files(".swift"))
	var found []check.Finding
	for _, file := range files {
		text, err := ctx.Read(file)
		if err != nil {
			return check.Result{}, err
		}
		found = append(found, switchedOff(file, text)...)
	}
	return check.Found(len(files), found...), nil
}

// switchedOff names each test in text that cannot fail.
func switchedOff(file, text string) []check.Finding {
	var found []check.Finding
	for _, w := range ways {
		for _, at := range w.pattern.FindAllStringIndex(text, -1) {
			found = append(found, check.Finding{
				File:    file,
				Line:    strings.Count(text[:at[1]], "\n") + 1,
				Rule:    "tests-stay-on",
				Message: fmt.Sprintf("a test is %s", w.says),
				Fix:     "turn it on and make it pass, or delete it",
			})
		}
	}
	return found
}
