package command

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	errs "github.com/gomatic/go-error"
)

// ErrInvalidPattern wraps a regular expression that fails to compile (-E/-w).
const ErrInvalidPattern errs.Const = "invalid pattern"

// GrepPattern is the pattern grep matches each line against: a literal
// substring by default, or a regular expression under -E/-w.
type GrepPattern string

// expression is regular-expression source text ready for regexp.Compile.
type expression string

// matcher reports whether a single line matches the configured pattern.
type matcher func([]byte) bool

// predicate reports whether a line should be emitted, after applying -v.
type predicate func([]byte) bool

// Grep returns a Command that filters lines matching pattern. pattern is a
// required positional argument; the remaining options select the match mode.
//
// Flags:
//   - GrepIgnoreCase (-i): case-insensitive matching
//   - GrepInvert (-v): emit non-matching lines
//   - GrepWholeLine (-x): match only when the whole line equals the pattern
//   - GrepExtended (-E): interpret the pattern as an extended regular expression
//   - GrepWord (-w): match only at word boundaries
//   - GrepLineNumbers (-n): prefix each emitted line with its line number
//   - GrepCount (-c): emit the count of matching lines instead of the lines
func Grep(pattern GrepPattern, options ...Option) gloo.Command[[]byte, []byte] {
	f := gloo.Configure(Settings{}, options...)
	match, err := compileMatcher(pattern, f)
	if err != nil {
		return patterns.Fail[[]byte](err)
	}
	return dispatch(f, predicateFor(match, f))
}

// dispatch selects the command shape implied by the output-changing flags.
func dispatch(f Settings, keep predicate) gloo.Command[[]byte, []byte] {
	if f.countEnabled {
		return countCommand(keep)
	}
	if f.lineNumbersEnabled {
		return lineNumberCommand(keep)
	}
	return filterCommand(keep)
}

// predicateFor wraps a matcher with the -v inversion.
func predicateFor(match matcher, f Settings) predicate {
	if f.invertEnabled {
		return func(line []byte) bool { return !match(line) }
	}
	return predicate(match)
}

// compileMatcher builds the matcher for pattern under f, returning an error only
// when a regular-expression mode (-E or -w) receives an invalid pattern.
func compileMatcher(pattern GrepPattern, f Settings) (matcher, error) {
	if expr, ok := regexExpr(pattern, f); ok {
		return regexMatcher(expr)
	}
	return fixedMatcher(pattern, f), nil
}

// regexExpr renders the regular-expression source for pattern when a regex mode
// (-w or -E) is active, reporting false when fixed-string matching applies.
func regexExpr(pattern GrepPattern, f Settings) (expression, bool) {
	if !bool(f.wordEnabled) && !bool(f.extendedEnabled) {
		return "", false
	}
	expr := expression(pattern)
	if !f.extendedEnabled {
		expr = expression(regexp.QuoteMeta(string(pattern)))
	}
	return caseFold(bounded(expr, f), f), true
}

// bounded limits where expr can match: the whole line under -x, or else between
// characters that are not a part of a word under -w. The groups bind the limits
// to the whole expression, so "ab|cd" has them on both branches.
func bounded(expr expression, f Settings) expression {
	switch {
	case bool(f.wholeLineEnabled):
		return "^(?:" + expr + ")$"
	case bool(f.wordEnabled):
		return `(?:^|\W)(?:` + expr + `)(?:\W|$)`
	default:
		return expr
	}
}

// caseFold prefixes the case-insensitive flag when -i is active.
func caseFold(expr expression, f Settings) expression {
	if f.ignoreCaseEnabled {
		return "(?i)" + expr
	}
	return expr
}

// regexMatcher compiles expr into a matcher, wrapping compile failures.
func regexMatcher(expr expression) (matcher, error) {
	re, err := regexp.Compile(string(expr))
	if err != nil {
		return nil, ErrInvalidPattern.With(err)
	}
	return re.Match, nil
}

// fixedMatcher builds a literal substring (or whole-line) matcher honoring -i.
func fixedMatcher(pattern GrepPattern, f Settings) matcher {
	needle := foldCase([]byte(pattern), f)
	test := bytes.Contains
	if f.wholeLineEnabled {
		test = bytes.Equal
	}
	return func(line []byte) bool { return test(foldCase(line, f), needle) }
}

// foldCase lowercases b when -i is active, leaving it untouched otherwise.
func foldCase(b []byte, f Settings) []byte {
	if f.ignoreCaseEnabled {
		return bytes.ToLower(b)
	}
	return b
}

// countCommand emits a single line: the number of lines satisfying keep.
func countCommand(keep predicate) gloo.Command[[]byte, []byte] {
	count := patterns.Reduce(0, func(n int, line []byte) int {
		if keep(line) {
			return n + 1
		}
		return n
	})
	return gloo.Pipe(
		count,
		patterns.Map(func(n int) ([]byte, error) { return strconv.AppendInt(nil, int64(n), 10), nil }),
	)
}

// filterCommand emits each line satisfying keep, unchanged.
func filterCommand(keep predicate) gloo.Command[[]byte, []byte] {
	return patterns.Filter(func(line []byte) (bool, error) { return keep(line), nil })
}

// lineNumberCommand emits each kept line prefixed with its 1-based line number.
func lineNumberCommand(keep predicate) gloo.Command[[]byte, []byte] {
	return patterns.StatefulFilterMap(func() func([]byte) ([]byte, bool, error) {
		n := 0
		return func(line []byte) ([]byte, bool, error) {
			n++
			return fmt.Appendf(nil, "%d:%s", n, line), keep(line), nil
		}
	})
}
