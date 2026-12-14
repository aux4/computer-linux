package main

import (
	"context"
	"reflect"
	"testing"
)

func TestVisibleMenuPaths(t *testing.T) {
	root := &node{loaded: true}
	add := func(parent *node, role, name string) *node {
		n := &node{parent: parent, role: role, name: name, loaded: true}
		n.states[stShowing/32] |= 1 << (stShowing % 32)
		parent.children = append(parent.children, n)
		parent.nchild++
		return n
	}
	bar := add(root, "menu bar", "")
	file := add(bar, "menu", "File")
	add(bar, "menu", "Edit")
	sub := add(file, "menu", "Recent")
	item := add(sub, "menu item", "Draft")
	check := func(want ...string) {
		t.Helper()
		got := visibleMenuPaths(context.Background(), &a11yBus{}, root)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	check("File", "Edit", "File > Recent", "File > Recent > Draft")
	item.states = [2]uint32{}
	check("File", "Edit", "File > Recent")
	sub.states = [2]uint32{}
	item.states[stShowing/32] |= 1 << (stShowing % 32)
	check("File", "Edit")
}
