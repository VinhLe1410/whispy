package parakeet

import "testing"

// TestBooster checks that a keyword pulls the decoder hard once it is under
// way, and only a little at the start of a word, where an ordinary word that
// shares its first letters should keep a clear lead.
func TestBooster(t *testing.T) {
	const (
		om = iota
		ar
		chi
		chy
		the
		blank
	)
	tok := newTokenizer(map[int]string{
		om: "\u2581om", ar: "ar", chi: "chi", chy: "chy", the: "\u2581the", blank: "<blank>",
	}, blank)
	b := newBooster(tok, []string{"Omarchy"}, 12)

	logits := func(m map[int]float32) []float32 {
		l := make([]float32, blank+1)
		for id, v := range m {
			l[id] = v
		}
		return l
	}

	// Two pieces into "omarchy", the piece that finishes it wins over the
	// one the model preferred by a wide margin.
	state := b.advance(b.advance(0, om), ar)
	if got := b.pick(logits(map[int]float32{chi: 9, chy: 4}), state, chi); got != chy {
		t.Errorf("inside the keyword picked %d, want chy", got)
	}
	// At the start of a word, a clearly preferred ordinary word stays.
	if got := b.pick(logits(map[int]float32{the: 9, om: 7}), 0, the); got != the {
		t.Errorf("at a word start picked %d, want the", got)
	}
	// Finishing the keyword returns to the start, and a token that leaves
	// a keyword does too.
	if s := b.advance(state, chy); s != 0 {
		t.Errorf("after the keyword state = %d, want 0", s)
	}
	if s := b.advance(b.advance(0, om), the); s != 0 {
		t.Errorf("after leaving the keyword state = %d, want 0", s)
	}
}
