#### Description

Release a foreground button.

This sends foreground input at the current pointer or specified coordinates. Pair down with up. Held buttons release after 15 seconds by default or when automation stops.

#### Usage

```bash
aux4 computer linux mouse up [--button <value>] [--feedback <value>] [--stable <value>]
```

- `--button`  Pointer button: left, middle or right.
- `--feedback`  Feedback after success: auto, changes, state, screen or none. Screen saves a temporary PNG.
- `--stable`  Require an unchanged view for this duration, for example 500ms.

#### Example

```bash
aux4 computer linux mouse up --button left
```

- `--expect-text`  Verify text after the action.

- `--expect-role`  Verify an accessible role after the action.

- `--expect-dialog`  Verify that a dialog is present (true) or absent (false).

- `--timeout`  Duration such as 5s. Verification defaults to 5s.
