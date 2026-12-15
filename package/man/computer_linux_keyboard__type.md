#### Description

Types text (any Unicode, emoji included) into the app's focused text element (`--app`, or the frontmost app).

By default it happens **in the background**: the text is inserted at the element's caret (replacing a selection)
through AT-SPI `EditableText`, so the app can stay behind other windows. Editors record it like typing, so the
document shows as modified. When no element has the focus (the window isn't active), the first visible editable text
element is used (multi-line first) and named in `element`. If the element doesn't accept text this way, `auto` types
real keystrokes through XTEST with the window brought forward, then restores the previously active window
(`"method":"xtest"`); `background` errors instead. `--delay` waits before typing (milliseconds).

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer linux keyboard type <text> [--app <name>] [--delay <ms>] [--mode auto|background|foreground] [--format interactive|json]
```

text      Text to type (positional)
--app     App: window class, accessibility name, process name, desktop id or pid (default: the frontmost app)
--delay   Milliseconds to wait before typing (default: `0`)
--mode    `auto` (default: background, falling back to real input), `background` (error instead of falling back) or `foreground` (real input)

#### Example

```bash
aux4 computer linux keyboard type "Hello from aux4" --app mousepad
```

```json
{"app":"Mousepad","element":{"label":"","ref":"0.0.2.0.0.0","role":"text"},"method":"accessibility","mode":"background","typed":15}
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
