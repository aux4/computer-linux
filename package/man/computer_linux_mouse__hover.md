#### Description

Move the pointer over a screen point without clicking.

This sends foreground input at the current pointer or specified coordinates. Pair down with up. Held buttons release after 15 seconds by default or when automation stops.

#### Usage

```bash
aux4 computer linux mouse hover [--x <value>] [--y <value>] [--duration <value>] [--feedback <value>] [--stable <value>]
```

- `--x`  Screen X coordinate.
- `--y`  Screen Y coordinate.
- `--duration`  Duration such as 300ms or 1s. Maximum 1m.
- `--feedback`  Feedback after success: auto, changes, state, screen or none. Screen saves a temporary PNG.
- `--stable`  Require an unchanged view for this duration, for example 500ms.

#### Example

```bash
aux4 computer linux mouse hover --x 10 --y 20 --duration 150ms
```

- `--expect-text`  Verify text after the action.

- `--expect-role`  Verify an accessible role after the action.

- `--expect-dialog`  Verify that a dialog is present (true) or absent (false).

- `--timeout`  Duration such as 5s. Verification defaults to 5s.
