package main

import "testing"

func TestInteractiveState(t *testing.T) {
	for _, tc := range []struct {
		role, iface, want string
		state             int
	}{
		{"text", ifEditableText, "fill", stEditable}, {"text", ifEditableText, "", stReadOnly},
		{"text", ifAction, "", stEditable}, {"password text", ifEditableText, "", stEditable},
		{"check box", ifAction, "check", stChecked}, {"push button", ifAction, "click", stFocused},
		{"slider", ifValue, "number", stFocused}, {"combo box", ifAction, "choose", stFocused},
		{"label", ifAction, "", stFocused}, {"push button", ifAction, "", stReadOnly},
	} {
		n := &node{ref: "0.1", role: tc.role, ifaces: map[string]bool{tc.iface: true}}
		for _, s := range []int{stEnabled, stSensitive, tc.state} {
			n.states[s/32] |= 1 << (s % 32)
		}
		commands, e := obj{}, obj{"frame": obj{}, "value": "private"}
		tagControl(n, e, commands, "")
		action, _ := e["action"].(string)
		if action != tc.want || action != "" && commands[action] == nil || e["frame"] != nil {
			t.Errorf("%s: %v %v", tc.role, e, commands)
		}
		if tc.want == "fill" && e["value"] != "" || tc.want == "check" && e["checked"] != true || isPasswordRole(tc.role) && e["value"] != nil {
			t.Errorf("%s: %v", tc.role, e)
		}
		n.states = [2]uint32{}
		if interaction(n) != "" {
			t.Errorf("disabled %s advertised an action", tc.role)
		}
	}
}

func TestInteractivePreservesChoices(t *testing.T) {
	o := obj{"elements": []any{obj{"role": "label", "label": "Name"}, obj{"action": "fill", "label": "Name", "ref": "0.1"}, obj{"action": "click", "label": "Remove", "ref": "0.2"}, obj{"action": "click", "label": "Remove", "ref": "0.3"}, obj{"role": "label", "label": "Warning"}}, "truncated": true}
	compactState(o, nil)
	if len(o["elements"].([]any)) != 4 || o["truncated"] != true {
		t.Fatal(o)
	}
}

func TestButtonByLabel(t *testing.T) {
	button := func(name string, states ...int) *node {
		n := &node{name: name, role: "push button", ref: "0.14", ifaces: map[string]bool{ifAction: true}}
		for _, s := range states {
			n.states[s/32] |= 1 << (s % 32)
		}
		return n
	}
	for _, name := range []string{"0", "7", "+", "=", "Save as", "Öffnen"} {
		n := button(name, stShowing, stEnabled, stSensitive)
		hidden := button(name, stEnabled, stSensitive)
		disabled := button(name, stShowing)
		got, e := buttonByLabel([]*node{hidden, n}, false, name)
		if e != nil || got != n {
			t.Fatalf("%q: %v", name, e)
		}
		for _, nodes := range [][]*node{{}, {hidden}, {disabled}, {n, n}, {disabled, n}} {
			if _, err := buttonByLabel(nodes, false, name); err == nil {
				t.Errorf("unsafe match for %q", name)
			}
		}
		if _, err := buttonByLabel([]*node{n}, true, name); err == nil {
			t.Error("accepted incomplete tree")
		}
		if _, err := buttonByLabel([]*node{n}, false, name+" "); err == nil {
			t.Error("fuzzy match")
		}
		n.role = "label"
		if _, err := buttonByLabel([]*node{n}, false, name); err == nil {
			t.Error("clicked static text")
		}
	}
}

func TestClickLabelSelectors(t *testing.T) {
	t.Setenv("AUX4_COMPUTER_DRY_RUN", "1")
	for _, key := range []string{"x", "y", "element", "count", "mode", "button", "app"} {
		args := map[string]string{"app": "Viewer", "label": "Zoom"}
		args[key] = map[string]string{"x": "0", "y": "0", "element": "1", "count": "2", "mode": "foreground", "button": "right", "app": ""}[key]
		if _, e := cmdClick(args); e == nil {
			t.Errorf("accepted invalid --%s", key)
		}
	}
}

func TestStateSuggestsOnlyUnambiguousLabels(t *testing.T) {
	for _, other := range []string{"Open", "Save"} {
		o := obj{"commands": obj{"click": interactionCommands["click"]}, "elements": []any{
			obj{"role": "push button", "action": "click", "label": "Save", "ref": "1"},
			obj{"role": "push button", "action": "click", "label": other, "ref": "2"},
		}}
		compactState(o, nil)
		if other != "Save" && o["commands"].(obj)["click"] != "computer element click --app <name> --label <exact button label>" {
			t.Fatal(o)
		}
		if (o["commands"].(obj)["click"] == interactionCommands["click"]) != (other == "Save") {
			t.Fatalf("%v", o)
		}
	}
}
