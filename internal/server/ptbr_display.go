// Brazilian Portuguese (pt-BR) display formatting helpers for outgoing HTTP responses
package server

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/chuma-beep/mathua/internal/engine"
)

var (
	rePTBRNumberRun    = regexp.MustCompile(`\d+(?:[.,]\d+)*`)
	rePTBRUSThousands  = regexp.MustCompile(`^\d{1,3}(?:,\d{3})+$`)
	rePTBRUSThousDec   = regexp.MustCompile(`^\d{1,3}(?:,\d{3})+\.\d+$`)
	rePTBRSimpleDec    = regexp.MustCompile(`^\d+\.\d+$`)
)

// formatPTBRText converts English number punctuation to pt-BR inside plain text
// and LaTeX math segments ($...$, $$...$$, \(...\), \[...\]).
// Math decimals use {,} so KaTeX does not add list spacing after a comma.
func formatPTBRText(s string) string {
	if s == "" || (!strings.ContainsRune(s, '.') && !strings.ContainsRune(s, ',')) {
		return s
	}
	var out strings.Builder
	var plain strings.Builder
	flushPlain := func() {
		if plain.Len() > 0 {
			out.WriteString(formatPTBRNumbers(plain.String(), ","))
			plain.Reset()
		}
	}

	i := 0
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			next := s[i+1]
			if next == '\\' || next == '$' {
				plain.WriteByte(s[i])
				plain.WriteByte(next)
				i += 2
				continue
			}
			if next == '(' || next == '[' {
				closeSeq := `\(`
				if next == '(' {
					closeSeq = `\)`
				} else {
					closeSeq = `\]`
				}
				end := strings.Index(s[i+2:], closeSeq)
				if end >= 0 {
					flushPlain()
					out.WriteString(s[i : i+2])
					out.WriteString(formatPTBRMathChunk(s[i+2 : i+2+end]))
					out.WriteString(closeSeq)
					i = i + 2 + end + 2
					continue
				}
			}
		}
		if s[i] == '$' {
			if i+1 < len(s) && s[i+1] == '$' {
				end := findUnescaped(s, "$$", i+2)
				if end >= 0 {
					flushPlain()
					out.WriteString("$$")
					out.WriteString(formatPTBRMathChunk(s[i+2 : end]))
					out.WriteString("$$")
					i = end + 2
					continue
				}
			} else {
				end := findUnescaped(s, "$", i+1)
				if end >= 0 {
					flushPlain()
					out.WriteByte('$')
					out.WriteString(formatPTBRMathChunk(s[i+1 : end]))
					out.WriteByte('$')
					i = end + 1
					continue
				}
			}
		}
		plain.WriteByte(s[i])
		i++
	}
	flushPlain()
	return out.String()
}

// formatPTBRMathChunk formats one LaTeX math body while treating \text{...}
// contents as plain text rather than math tuples.
func formatPTBRMathChunk(s string) string {
	var out strings.Builder
	var mathBuf strings.Builder
	flushMath := func() {
		if mathBuf.Len() > 0 {
			formatted := formatPTBRNumbers(mathBuf.String(), "{,}")
			out.WriteString(replaceMathCommas(formatted))
			mathBuf.Reset()
		}
	}

	i := 0
	for i < len(s) {
		prefixLen := 0
		if strings.HasPrefix(s[i:], `\text{`) {
			prefixLen = len(`\text{`)
		} else if strings.HasPrefix(s[i:], `\textrm{`) {
			prefixLen = len(`\textrm{`)
		}
		if prefixLen > 0 {
			end := findMatchingBrace(s, i+prefixLen)
			if end >= 0 {
				flushMath()
				out.WriteString(s[i : i+prefixLen])
				out.WriteString(formatPTBRNumbers(s[i+prefixLen:end], ","))
				out.WriteByte('}')
				i = end + 1
				continue
			}
		}
		mathBuf.WriteByte(s[i])
		i++
	}
	flushMath()
	return out.String()
}

// replaceMathCommas converts list/tuple separators (", ") in math mode to "; ",
// skipping LaTeX thin spaces (\,).
func replaceMathCommas(s string) string {
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == ',' && i+1 < len(s) && s[i+1] == ' ' {
			if i == 0 || s[i-1] != '\\' {
				out.WriteString("; ")
				i++
				continue
			}
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

// formatPTBRNumbers rewrites US thousands (1,000 -> 1.000) and simple decimals
// (3.14 -> 3,14 or 3{,}14) in a single pass, leaving URLs and dotted chains
// (like 1.2.3 or v1.2) untouched.
func formatPTBRNumbers(s string, decimal string) string {
	matches := rePTBRNumberRun.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var out strings.Builder
	cursor := 0
	for _, m := range matches {
		start, end := m[0], m[1]
		out.WriteString(s[cursor:start])
		tok := s[start:end]

		if isSkippedNumberContext(s, start) {
			out.WriteString(tok)
		} else if rePTBRUSThousDec.MatchString(tok) {
			dot := strings.LastIndexByte(tok, '.')
			intPart := strings.ReplaceAll(tok[:dot], ",", ".")
			out.WriteString(intPart)
			out.WriteString(decimal)
			out.WriteString(tok[dot+1:])
		} else if rePTBRUSThousands.MatchString(tok) {
			out.WriteString(strings.ReplaceAll(tok, ",", "."))
		} else if rePTBRSimpleDec.MatchString(tok) {
			out.WriteString(strings.Replace(tok, ".", decimal, 1))
		} else {
			out.WriteString(tok)
		}
		cursor = end
	}
	out.WriteString(s[cursor:])
	return out.String()
}

// isSkippedNumberContext returns true when a number token sits inside a URL or
// immediately follows a letter or underscore (e.g. v1.2, item_1.5).
func isSkippedNumberContext(s string, start int) bool {
	if start > 0 {
		prev, _ := utf8.DecodeLastRuneInString(s[:start])
		if unicode.IsLetter(prev) || prev == '_' {
			return true
		}
	}
	// Find the enclosing whitespace-delimited word and skip URLs.
	wordStart := start
	for wordStart > 0 && !isASCIIWhitespace(s[wordStart-1]) {
		wordStart--
	}
	wordEnd := start
	for wordEnd < len(s) && !isASCIIWhitespace(s[wordEnd]) {
		wordEnd++
	}
	word := s[wordStart:wordEnd]
	return strings.Contains(word, "://") || strings.HasPrefix(word, "www.")
}

func isASCIIWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// findUnescaped finds the first occurrence of delim starting at from that is not
// preceded by an odd number of backslashes.
func findUnescaped(s, delim string, from int) int {
	idx := from
	for idx < len(s) {
		pos := strings.Index(s[idx:], delim)
		if pos < 0 {
			return -1
		}
		abs := idx + pos
		backslashes := 0
		for j := abs - 1; j >= 0 && s[j] == '\\'; j-- {
			backslashes++
		}
		if backslashes%2 == 0 {
			return abs
		}
		idx = abs + 1
	}
	return -1
}

// findMatchingBrace returns the index of the '}' closing the '{' immediately
// before start, ignoring escaped braces (\{ and \}).
func findMatchingBrace(s string, start int) int {
	depth := 1
	for i := start; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if s[i] == '{' {
			depth++
		} else if s[i] == '}' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// formatPTBRAnswer formats a canonical expected_answer string for display.
// For tuple and ordering types, every comma is a separator (never thousands),
// so a single pass keeps cases like (1,100) as (1;100).
func formatPTBRAnswer(s, gradingType string) string {
	if s == "" {
		return s
	}
	if strings.ContainsRune(s, '$') || strings.Contains(s, `\(`) || strings.Contains(s, `\[`) {
		return formatPTBRText(s)
	}
	if gradingType == "tuple" || gradingType == "ordering" {
		var out strings.Builder
		out.Grow(len(s))
		for i := 0; i < len(s); i++ {
			b := s[i]
			if b == ',' {
				out.WriteByte(';')
			} else if b == '.' && i > 0 && i+1 < len(s) && isDigit(s[i-1]) && isDigit(s[i+1]) {
				out.WriteByte(',')
			} else {
				out.WriteByte(b)
			}
		}
		return out.String()
	}
	return replaceMathCommas(formatPTBRNumbers(s, ","))
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// formatPTBRQuestion returns a shallow copy of q with Question formatted for pt-BR.
func formatPTBRQuestion(q *engine.Question) *engine.Question {
	if q == nil {
		return nil
	}
	cp := *q
	cp.Question = formatPTBRText(q.Question)
	return &cp
}

// formatPTBRAnswerResult returns a shallow copy of r with user-facing text and
// ExpectedAnswer formatted for pt-BR.
func formatPTBRAnswerResult(r *engine.AnswerResult, gradingType string) *engine.AnswerResult {
	if r == nil {
		return nil
	}
	cp := *r
	cp.Feedback = formatPTBRText(r.Feedback)
	cp.Diagnosis = formatPTBRText(r.Diagnosis)
	cp.Explanation = formatPTBRText(r.Explanation)
	cp.ExpectedAnswer = formatPTBRAnswer(r.ExpectedAnswer, gradingType)
	return &cp
}