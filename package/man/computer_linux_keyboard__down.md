#### Description

Press and hold a foreground key until up, stop or timeout.

This sends foreground input. Check focus first. Use letters, digits, F1 through F12, navigation keys, enter, space, tab, escape, shift, ctrl, alt or super. Pair down with up.

#### Usage

```bash
aux4 computer linux keyboard down [--key <value>] [--duration <value>] [--feedback <value>] [--stable <value>]
```

- `--key`  Single key such as enter, shift, ctrl, space, a, left or f5.
- `--duration`  Duration such as 300ms or 1s. Maximum 1m. Down accepts at least 100ms and releases automatically after 15s by default.
- `--feedback`  Feedback after success: auto, changes, state, screen or none. Screen saves a temporary PNG.
- `--stable`  Require an unchanged view for this duration, for example 500ms.

#### Example

```bash
aux4 computer linux keyboard down shift
```

- `--expect-text`  Verify text after the action.

- `--expect-role`  Verify an accessible role after the action.

- `--expect-dialog`  Verify that a dialog is present (true) or absent (false).

- `--timeout`  Duration such as 5s. Verification defaults to 5s.
