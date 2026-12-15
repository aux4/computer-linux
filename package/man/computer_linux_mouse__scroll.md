#### Description

With `--app`, scrolls in the target app. `--dy` is the vertical delta in pixels (negative scrolls down), `--dx` the horizontal one.
`--x`/`--y` pick the scroll area (window-relative with `--app`); without them, the scroll area around the focused
text element (or the window's first one) is used.

Targeted scrolling starts **in the background**: the scroll area's scroll bar value is moved through AT-SPI
(`"method":"accessibility"`, with the new `vertical`/`horizontal` position from `0` to `1`). Otherwise `auto` scrolls
the wheel for real at the point through XTEST (about 50 pixels per wheel step) and restores the pointer and active
window; `background` errors instead. Pass negative values with `=`: `--dy=-200`.

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. The platform command defaults to a JSON receipt.

With no target, `mouse scroll` sends a wheel event at the current mouse position without moving the pointer.
It scrolls down by about 200 pixels. Use `--direction up` to reverse it or `--direction down --dy 400` to set the distance.
An explicit direction uses the magnitude of `--dy`. A horizontal-only `--dx` keeps vertical movement at zero.
Pass `--app`, coordinates, or `--mode background` for app-targeted scrolling.

#### Usage

```bash
aux4 computer linux mouse scroll [--direction up|down] [--x <x> --y <y>] [--dx=<pixels>] [--dy=<pixels>] [--app <name>] [--mode auto|background|foreground] [--format interactive|json]
```

--x      X to scroll at (window-relative with `--app`)
--y      Y to scroll at (window-relative with `--app`)
--dx     Horizontal delta (default: `0`)
--dy     Vertical delta, negative scrolls down (default: `0`)
--app     App: window class, accessibility name, process name, desktop id or pid (default: the frontmost app)
--mode    `auto` (default: background, falling back to real input), `background` (error instead of falling back) or `foreground` (real input)

#### Example

```bash
aux4 computer linux mouse scroll
aux4 computer linux mouse scroll --direction up
aux4 computer linux mouse scroll --direction down --dy 400
```

```bash
aux4 computer linux mouse scroll --app mousepad --dy=-400
```

```json
{"app":"Mousepad","dx":0,"dy":-400,"method":"accessibility","mode":"background","screen":{"x":421,"y":372.5},"vertical":0.083}
```

#### Action feedback

Use `--feedback auto|changes|state|screen|none` to select feedback. Screen saves a temporary PNG. Add `--stable 300ms` to wait for a quiet accessibility view with auto, changes or state.

Use `--expect-text` and/or `--expect-role`, or `--expect-dialog true|false`, with an optional `--timeout 5s`. Check `executed`, `changed`, `verified` and `elapsed` in the receipt. Failed verification exits nonzero after the action. Inspect before retrying.
