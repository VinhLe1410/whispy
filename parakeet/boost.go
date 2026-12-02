package parakeet

import "strings"

// booster biases greedy decoding towards a list of keywords, the way NeMo's
// phrase boosting does for TDT models: at each step a token that would
// continue a keyword gets a bonus on its logit before the argmax. Nothing is
// retrained and the networks run unchanged; only the choice between their
// outputs moves.
//
// Keywords are matched by characters, lower cased, rather than by a fixed
// tokenization of each keyword. The model is free to spell a keyword with any
// pieces it likes ("▁om" "ar" "chy" or "▁o" "mar" "chy"), so every token whose
// text walks along a keyword from where the transcript is counts.
//
// The bonus grows with the square of how much of the keyword a token would
// complete. A token that only starts a keyword, like "▁th" for thinkpad, gets
// a small push, and one deep into a keyword gets most of it. Greedy decoding
// cannot take back a keyword it started and then left, so a strong push on
// starts bends ordinary words: with a linear ramp, "not limited to" came back
// as "not think it's" for thinkpad, and "product" as "Product" for podman. The
// square kept every ordinary word of 22 test dictations unchanged at a boost
// of 12 while still fixing most of the keywords in them.
type booster struct {
	score float32
	// next maps a trie node to the tokens that continue a keyword from it,
	// and the node each lands on. Node 0 is the start of a word.
	next []map[int]int
	// progress is how far through its keyword a node is, from 0 to 1, by the
	// shortest keyword it can still become.
	progress []float32
	// final says a keyword ends at a node.
	final []bool
}

type trieNode struct {
	children map[rune]int
	final    bool
}

// newBooster builds a booster for the keywords over a vocabulary. It returns
// nil when there is nothing to boost.
func newBooster(t *tokenizer, keywords []string, score float32) *booster {
	if score <= 0 {
		return nil
	}
	nodes := []trieNode{{children: map[rune]int{}}}
	for _, kw := range keywords {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw == "" {
			continue
		}
		// A keyword starts a word, which the vocabulary spells as a leading
		// boundary marker and this trie as a leading space.
		n := 0
		for _, r := range " " + kw {
			c, ok := nodes[n].children[r]
			if !ok {
				c = len(nodes)
				nodes = append(nodes, trieNode{children: map[rune]int{}})
				nodes[n].children[r] = c
			}
			n = c
		}
		nodes[n].final = true
	}
	if len(nodes) == 1 {
		return nil
	}

	depth := make([]int, len(nodes))
	var setDepth func(n, d int)
	setDepth = func(n, d int) {
		depth[n] = d
		for _, c := range nodes[n].children {
			setDepth(c, d+1)
		}
	}
	setDepth(0, 0)
	remaining := make([]int, len(nodes))
	var setRemaining func(n int) int
	setRemaining = func(n int) int {
		best := -1
		if nodes[n].final {
			best = 0
		}
		for _, c := range nodes[n].children {
			if r := setRemaining(c) + 1; best < 0 || r < best {
				best = r
			}
		}
		remaining[n] = best
		return best
	}
	setRemaining(0)

	b := &booster{
		score:    score,
		next:     make([]map[int]int, len(nodes)),
		progress: make([]float32, len(nodes)),
		final:    make([]bool, len(nodes)),
	}
	for n := range nodes {
		b.next[n] = map[int]int{}
		b.final[n] = nodes[n].final
		if total := depth[n] + remaining[n]; total > 0 {
			f := float32(depth[n]) / float32(total)
			b.progress[n] = f * f
		}
	}
	for id := range t.vocab {
		if id == t.blankID || t.isControl(id) {
			continue
		}
		text, boundary := t.piece(id)
		if boundary {
			text = " " + text
		}
		text = strings.ToLower(text)
		if text == "" {
			continue
		}
		for n := range nodes {
			cur, ok := n, true
			for _, r := range text {
				if cur, ok = nodes[cur].children[r]; !ok {
					break
				}
			}
			if ok {
				b.next[n][id] = cur
			}
		}
	}
	return b
}

// pick returns the token to emit at a step: the argmax of the logits after
// every token that continues a keyword from state, or starts one when a word
// can start, has had its bonus added.
func (b *booster) pick(logits []float32, state int, best int) int {
	bestScore := logits[best]
	try := func(id, to int) {
		if id >= len(logits) {
			return
		}
		if s := logits[id] + b.score*b.progress[to]; s > bestScore {
			best, bestScore = id, s
		}
	}
	for id, to := range b.next[state] {
		try(id, to)
	}
	if state != 0 {
		for id, to := range b.next[0] {
			if _, ok := b.next[state][id]; !ok {
				try(id, to)
			}
		}
	}
	return best
}

// advance returns the state after a token is emitted: further along a
// keyword, at the start of a new one, or back at the start.
func (b *booster) advance(state, token int) int {
	if to, ok := b.next[state][token]; ok {
		return b.settle(to)
	}
	if to, ok := b.next[0][token]; ok {
		return b.settle(to)
	}
	return 0
}

// settle sends a finished keyword with nothing longer to become back to the
// start, so the next word can begin another one.
func (b *booster) settle(n int) int {
	if b.final[n] && len(b.next[n]) == 0 {
		return 0
	}
	return n
}
