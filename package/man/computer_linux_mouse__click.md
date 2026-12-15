#### Description

Click at screen coordinates or coordinates relative to an app window. Coordinates are screen points, or window-relative with `--app`. Use `--count 2` for a double-click or `--button right` for a secondary click. Use `element click` for an accessibility reference.

#### Usage

```bash
aux4 computer linux mouse click [--x <value>] [--y <value>] [--button <value>] [--count <value>] [--app <value>] [--mode <value>] [--format <value>]
```

- `--x`  X coordinate (window-relative with --app, screen pixels without).
- `--y`  Y coordinate (window-relative with --app, screen pixels without).
- `--button`  left or right.
- `--count`  Click count, e.g. 2 for a double-click.
- `--app`  App name, WM_CLASS, process name or pid (default: the frontmost app).
- `--mode`  auto (background, falling back to real input), background (error instead of falling back) or foreground (real input).
- `--format`  Return JSON directly or use interactive to include updated controls.

#### Example

```bash
aux4 computer linux mouse click --x 100 --y 200
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
