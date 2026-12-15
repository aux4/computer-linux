#### Description

Press a dialog button by title. Choose a button title returned by `dialog read`. Check the result before repeating an action.

#### Usage

```bash
aux4 computer linux dialog click [--app <value>] --button <value> [--mode <value>] [--format <value>]
```

- `--app`  App to check (default: the frontmost app, then every app).
- `--button`  Button title.
- `--mode`  auto (background, falling back to real input), background (error instead of falling back) or foreground (real input).
- `--format`  Return JSON directly or use interactive to include updated controls.

#### Example

```bash
aux4 computer linux dialog click --app Editor --button "Cancel"
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
