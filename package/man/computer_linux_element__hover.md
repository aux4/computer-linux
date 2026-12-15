#### Description

Hover the referenced element.

#### Usage

```bash
aux4 computer linux element hover [--app <value>] [--element <value>] [--duration <value>] [--format <value>] [--feedback <value>] [--stable <value>] [--expect-text <value>] [--expect-role <value>] [--expect-dialog <value>] [--timeout <value>]
```

- `--app`  Target app. Defaults to the frontmost app for accessibility.
- `--element`  Current element reference from state, element read or element find
- `--duration`  Duration such as 2s.
- `--format`  Return interactive feedback or the raw JSON receipt.
- `--feedback`  Feedback after success: auto, changes, state, screen or none. Screen saves a temporary PNG.
- `--stable`  Require an unchanged view for this duration, for example 500ms.
- `--expect-text`  Verify text after the action.
- `--expect-role`  Verify an accessible role after the action.
- `--expect-dialog`  Verify that a dialog is present (true) or absent (false).
- `--timeout`  Duration such as 5s. Verification defaults to 5s.
