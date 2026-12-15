#### Description

Raises a window and activates it (`_NET_ACTIVE_WINDOW`). Foreground by nature: always `"mode":"foreground"`, nothing
is restored, and `--mode background` is refused.

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer linux window raise [--app <name>] [--title <title> | --index <n>] [--format interactive|json]
```

--app     App whose window to use (default: the frontmost app)
--title   Window title: exact match first, then contained (case-insensitive)
--index   Window index from `window list`
--mode    `auto` (default) or `foreground`; `background` is refused

#### Example

```bash
aux4 computer linux window raise --app galculator | jq -c '{frontmost, mode}'
```

```json
{"frontmost":true,"mode":"foreground"}
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
