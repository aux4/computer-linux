#### Description

Press and hold a foreground button until up, stop or timeout.

This sends foreground input at the current pointer or specified coordinates. Pair down with up. Held buttons release after 15 seconds by default or when automation stops.

#### Usage

```bash
aux4 computer linux mouse down [--button <value>] [--duration <value>] [--feedback <value>] [--stable <value>]
```

- `--button`  Pointer button: left, middle or right.
- `--duration`  Duration such as 300ms or 1s. Maximum 1m. Down accepts at least 100ms and releases automatically after 15s by default.
- `--feedback`  Feedback after success: auto, changes, state, screen or none. Screen saves a temporary PNG.
- `--stable`  Require an unchanged view for this duration, for example 500ms.

#### Example

```bash
aux4 computer linux mouse down --button left
```

- `--expect-text`  Verify text after the action.

- `--expect-role`  Verify an accessible role after the action.

- `--expect-dialog`  Verify that a dialog is present (true) or absent (false).

- `--timeout`  Duration such as 5s. Verification defaults to 5s.
