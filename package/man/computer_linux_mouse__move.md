#### Description

Moves the mouse pointer to a screen point through XTEST, without clicking. Always real input (`"mode":"foreground"`).
Not available on Wayland.

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer linux mouse move --x <x> --y <y>
```

--x   X in screen pixels
--y   Y in screen pixels

#### Example

```bash
aux4 computer linux mouse move --x 500 --y 300
```

```json
{"mode":"foreground","x":500,"y":300}
```
