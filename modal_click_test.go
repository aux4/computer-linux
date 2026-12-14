package main

import "testing"

func TestModalClick(t *testing.T) {
	window := func(ref string, states ...int) *node {
		w := &node{loaded: true, ref: ref, role: "dialog"}
		for _, bit := range states {
			w.states[bit/32] |= 1 << (bit % 32)
		}
		return w
	}
	modal := window("1", stModal, stShowing)
	for _, tc := range []struct {
		name    string
		windows []*node
		ref     string
		blocked bool
	}{
		{"behind modal", []*node{modal}, "0.1", true},
		{"modal control", []*node{modal}, "1.0", false},
		{"different window with shared prefix", []*node{modal}, "10.1", true},
		{"modeless dialog", []*node{window("1", stShowing)}, "0.1", false},
		{"hidden modal", []*node{window("1", stModal)}, "0.1", false},
		{"minimized modal", []*node{window("1", stModal, stShowing, stIconified)}, "0.1", false},
		{"nested active", []*node{modal, window("2", stModal, stShowing, stActive)}, "1.0", true},
		{"nested control", []*node{modal, window("2", stModal, stShowing, stActive)}, "2.0", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := &appInfo{root: &node{children: tc.windows}}
			err := (&a11yBus{}).checkModalClick(app, &node{ref: tc.ref})
			if (err != nil) != tc.blocked {
				t.Fatalf("got error %v, want blocked %v", err, tc.blocked)
			}
		})
	}
}
