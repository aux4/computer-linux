#### Description

Enters (`true`, the default) or leaves (`false`) full screen through `_NET_WM_STATE_FULLSCREEN` and waits up to 5s.
Leaving full screen puts the window back where the window manager decides.

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer linux window fullscreen [true|false] [--app <name>] [--title <title> | --index <n>] [--mode auto|background|foreground] [--format interactive|json]
```

--app     App whose window to use (default: the frontmost app)
--title   Window title: exact match first, then contained (case-insensitive)
--index   Window index from `window list`
--enabled `true` to enter full screen (default), `false` to leave it
--mode    `auto` (default: background, falling back to real input), `background` (error instead of falling back) or `foreground` (real input)

#### Example

```bash
aux4 computer linux window fullscreen true --app mousepad | jq -c '.after.frame, .after.fullscreen'
```

```json
{"height":800,"width":1280,"x":0,"y":0}
true
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
