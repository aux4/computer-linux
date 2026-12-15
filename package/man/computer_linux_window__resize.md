#### Description

Resizes a window's content to `--width`/`--height` pixels (give one to keep the other). Apps enforce minimum and
maximum sizes: when the result differs, a `note` gives the size it kept.

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer linux window resize [--width <pixels>] [--height <pixels>] [--app <name>] [--title <title> | --index <n>] [--mode auto|background|foreground] [--format interactive|json]
```

--app     App whose window to use (default: the frontmost app)
--title   Window title: exact match first, then contained (case-insensitive)
--index   Window index from `window list`
--width   New width (default: keep)
--height  New height (default: keep)
--mode    `auto` (default: background, falling back to real input), `background` (error instead of falling back) or `foreground` (real input)

#### Example

```bash
aux4 computer linux window resize --app mousepad --width 600 --height 400
```

```json
{
  "action": "resize",
  "after": {
    "frame": {
      "height": 400,
      "width": 600,
      "x": 120,
      "y": 140
    },
    "fullscreen": false,
    "id": 4194307,
    "index": 0,
    "minimized": false,
    "ref": "0",
    "title": "*Untitled 1 - Mousepad"
  },
  "app": "Mousepad",
  "before": {
    "frame": {
      "height": 480,
      "width": 640,
      "x": 120,
      "y": 140
    },
    "fullscreen": false,
    "id": 4194307,
    "index": 0,
    "minimized": false,
    "ref": "0",
    "title": "*Untitled 1 - Mousepad"
  },
  "method": "_NET_MOVERESIZE_WINDOW",
  "mode": "background",
  "requested": {
    "height": 400,
    "width": 600
  }
}
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
