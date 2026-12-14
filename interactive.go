package main

// Templates never contain text from the accessibility tree. The caller supplies
// the target app, the current ref and the requested value separately.
var interactionCommands = map[string]string{
	"click":  "computer element click --app <name> --element <ref>",
	"fill":   "computer element set --app <name> --element <ref> --value <text>",
	"number": "computer element set --app <name> --element <ref> --value <number>",
	"check":  "computer element set --app <name> --element <ref> --checked <true|false>",
	"choose": "computer element set --app <name> --element <ref> --option <title>",
}

func interaction(n *node) string {
	if n.ref == "" || n.has(stReadOnly) || !n.has(stEnabled) || !n.has(stSensitive) || isPasswordRole(n.role) {
		return ""
	}
	switch n.role {
	case "combo box":
		return "choose"
	case "slider", "spin button":
		if n.ifaces[ifValue] || n.ifaces[ifEditableText] && n.has(stEditable) {
			return "number"
		}
	case "text", "entry", "document text", "search box", "editbar":
		if n.ifaces[ifEditableText] && n.has(stEditable) {
			return "fill"
		}
	case "check box", "toggle button", "switch", "check menu item":
		if n.ifaces[ifAction] {
			return "check"
		}
	default:
		if actionableRoles[n.role] && !isTextInputRole(n.role) && n.ifaces[ifAction] {
			return "click"
		}
	}
	return ""
}

func tagControl(n *node, e, commands obj, value string) {
	delete(e, "frame")
	if isPasswordRole(n.role) {
		delete(e, "value")
		e["protected"] = true
		return
	}
	if n.has(stReadOnly) {
		e["readOnly"] = true
	}
	if !n.has(stEnabled) || !n.has(stSensitive) {
		e["enabled"] = false
	}
	if action := interaction(n); action != "" {
		e["action"] = action
		commands[action] = interactionCommands[action]
		switch action {
		case "check":
			e["checked"] = n.has(stChecked) || n.has(stPressed)
		case "fill", "number":
			e["value"] = cut(value, 80)
		}
	}
}

func compactState(o obj, dlg *node) {
	// A field's adjacent caption often repeats its accessible name verbatim.
	// Never combine two actionable controls, even when their names match.
	if elements, ok := o["elements"].([]any); ok {
		visible := elements[:0]
		for i, v := range elements {
			e := v.(obj)
			if e["role"] == "label" && e["value"] == nil && e["focused"] == nil {
				if e["label"] == "" {
					continue
				}
				if i+1 < len(elements) {
					next := elements[i+1].(obj)
					if next["action"] != nil && e["label"] == next["label"] {
						continue
					}
				}
			}
			visible = append(visible, e)
		}
		o["elements"] = visible
		// Advertise labels only when every clickable target can be named uniquely.
		labels := map[string]bool{}
		for _, item := range visible {
			e := item.(obj)
			if e["action"] != "click" {
				continue
			}
			name, _ := e["label"].(string)
			if name == "" || labels[name] || e["role"] != "push button" {
				labels = nil
				break
			}
			labels[name] = true
		}
		if len(labels) > 0 {
			if commands, ok := o["commands"].(obj); ok {
				commands["click"] = "computer element click --app <name> --label <exact button label>"
			}
		}
	}
	delete(o, "depth")
	delete(o, "frontmost")
	if wins, ok := o["windows"].([]any); ok {
		for _, v := range wins {
			if w, ok := v.(obj); ok {
				delete(w, "frame")
			}
		}
	}
	if f, ok := o["focused"].(obj); ok {
		for _, k := range []string{"frame", "center", "windowCenter"} {
			delete(f, k)
		}
		if role, _ := f["role"].(string); isPasswordRole(role) {
			delete(f, "value")
		} else if v, ok := f["value"].(string); ok {
			f["value"] = cut(v, 80)
		}
	}
	if d, ok := o["dialog"].(obj); ok && dlg != nil {
		d["modal"] = dlg.has(stModal)
		delete(d, "frame")
		delete(d, "fields")
		if buttons, ok := d["buttons"].([]any); ok {
			for _, v := range buttons {
				if b, ok := v.(obj); ok {
					for _, k := range []string{"frame", "center", "windowCenter", "title", "role", "focused"} {
						delete(b, k)
					}
				}
			}
		}
	}
}
