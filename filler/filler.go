// Package filler drops the hesitation sounds speech to text writes down: "um",
// "uh", "erm", "hmm" and "mm-hmm". Parakeet transcribes them on purpose, since
// its training transcripts keep them, so a dictation reads "the, um, thing"
// unless something takes them out.
package filler

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// words are the fillers, lower cased, without punctuation. Only whole words
// count, so "umbrella" and "drum" stay.
var words = map[string]bool{
	"um": true, "umm": true, "ummm": true, "uhm": true,
	"uh": true, "uhh": true, "uhhh": true,
	"erm": true,
	"hmm": true, "hmmm": true, "mm": true, "mmm": true,
	"mm-hmm": true, "mhm": true,
}

// Filler removes fillers. The zero value is ready to use.
type Filler struct{}

// Replace drops every filler word. A full stop or question mark the filler
// carried moves to the word before it when that word has none, since it ended
// the sentence; a comma goes with the filler. A filler that opened a sentence
// hands its capital letter to the word after it. Text without a filler comes
// back untouched.
func (Filler) Replace(s string) string {
	fields := strings.Fields(s)
	out := make([]string, 0, len(fields))
	capitalizeNext := false
	changed := false
	for _, f := range fields {
		core := strings.TrimRight(f, ".,!?;:")
		trail := f[len(core):]
		if !words[strings.ToLower(core)] {
			if capitalizeNext {
				f = capitalize(f)
				capitalizeNext = false
			}
			out = append(out, f)
			continue
		}
		changed = true
		end := strings.TrimLeft(trail, ",;:")
		if end != "" && len(out) > 0 && !strings.ContainsAny(out[len(out)-1][len(out[len(out)-1])-1:], ".,!?;:") {
			out[len(out)-1] += end[:1]
		}
		if r, _ := utf8.DecodeRuneInString(core); unicode.IsUpper(r) && (len(out) == 0 || endsSentence(out[len(out)-1])) {
			capitalizeNext = true
		}
	}
	if !changed {
		return s
	}
	return strings.Join(out, " ")
}

func endsSentence(word string) bool {
	return strings.HasSuffix(word, ".") || strings.HasSuffix(word, "!") || strings.HasSuffix(word, "?")
}

func capitalize(word string) string {
	r, size := utf8.DecodeRuneInString(word)
	return string(unicode.ToUpper(r)) + word[size:]
}
