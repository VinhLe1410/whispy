package filler

import "testing"

func TestReplace(t *testing.T) {
	cases := []struct{ in, want string }{
		{"basically the um that I just did", "basically the that I just did"},
		{"I think, um, we should ship it.", "I think, we should ship it."},
		{"Um I'm just working on it.", "I'm just working on it."},
		{"It works. Uh, can you check it?", "It works. Can you check it?"},
		{"that is done um.", "that is done."},
		{"Mm-hmm.", ""},
		{"bring an umbrella and a drum", "bring an umbrella and a drum"},
		{"no fillers here.", "no fillers here."},
	}
	for _, c := range cases {
		if got := (Filler{}).Replace(c.in); got != c.want {
			t.Errorf("Replace(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
