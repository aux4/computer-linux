#### Description

Restores an app's minimized windows without bringing it to the front; if the window manager activates it anyway, the
previously active window is put back (`restored`).

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer linux app unhide <app>
```

--app   App name, window class or pid

#### Example

```bash
aux4 computer linux app unhide mousepad
```

```json
{
  "app": "Mousepad",
  "before": {
    "hidden": true
  },
  "changed": true,
  "hidden": false,
  "method": "map",
  "mode": "background",
  "pid": 3757,
  "restored": {
    "frontmost": true
  }
}
```
