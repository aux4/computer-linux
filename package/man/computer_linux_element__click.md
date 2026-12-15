#### Description

Press an element using its current accessibility reference. Use a fresh element reference from `state` or `element find`. Use `mouse click` for coordinates. On Linux, `--app` and `--label` can target a unique visible button.

#### Usage

```bash
aux4 computer linux element click [--button <value>] [--count <value>] [--element <value>] [--label <value>] [--app <value>] [--mode <value>] [--format <value>]
```

- `--button`  left or right.
- `--count`  Click count, e.g. 2 for a double-click.
- `--element`  Current element reference from state, element read or element find.
- `--label`  Exact visible button label in --app (Linux). Use instead of --element or coordinates.
- `--app`  Target app, defaulting to the frontmost app.
- `--mode`  auto (background, falling back to real input), background (error instead of falling back) or foreground (real input).
- `--format`  Return JSON directly or use interactive to include updated controls.

#### Example

```bash
aux4 computer linux element click --app Editor --element 0.1
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
