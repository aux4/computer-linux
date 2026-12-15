#### Description

Presses a key combo such as `ctrl+s`, `ctrl+shift+n`, `alt+f4` or `enter`. The last part is the key; the others are
modifiers: `ctrl`/`control`, `shift`, `alt`/`option`, `super`/`win`/`meta`. **`cmd`/`command` mean `ctrl`**, so the
same combo works on every provider. Keys: letters, digits, punctuation, `enter`, `tab`, `space`, `escape`,
`backspace` (also `delete`), `forwarddelete`, arrows, `home`, `end`, `pageup`, `pagedown`, `f1`-`f24`.

- **Without `--app`** — a system-wide shortcut, sent as real input to whatever has the focus (`"mode":"foreground"`);
  `--mode background` is refused.
- **With `--app`** — in the background when the app has an enabled menu item with that accelerator: the item is
  activated through AT-SPI (`"method":"menu"`, `menuItem`). `ctrl+a` selects all the text of the focused element
  (`"method":"accessibility"`). Otherwise `auto` brings the window forward, presses the keys and restores the
  previously active window; `background` errors.

`--delay` waits before pressing (milliseconds).

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer linux keyboard shortcut <keys> [--app <name>] [--delay <ms>] [--mode auto|background|foreground] [--format interactive|json]
```

keys      Key combo, e.g. `ctrl+shift+s` (positional)
--app     Run the shortcut in this app (default: system-wide)
--delay   Milliseconds to wait before pressing (default: `0`)
--mode    `auto` (default: background, falling back to real input), `background` (error instead of falling back) or `foreground` (real input)

#### Example

```bash
aux4 computer linux keyboard shortcut ctrl+c --app galculator
```

```json
{"app":"Galculator","keys":"ctrl+c","menuItem":"Copy Display Value","method":"menu","mode":"background"}
```

```bash
aux4 computer linux keyboard shortcut ctrl+alt+t
```

```json
{"keys":"ctrl+alt+t","method":"xtest","mode":"foreground"}
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
