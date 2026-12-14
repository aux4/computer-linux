#### Description

List all visible windows, or the windows of one app including minimized windows. With no arguments, list visible windows across applications. With `--app`, list the target app’s windows including minimized windows. Use the resulting index with other window commands.

#### Usage

```bash
aux4 computer linux window list [--app <value>]
```

- `--app`  App name or platform identifier. Omit for all visible windows.

#### Example

```bash
aux4 computer linux window list --app Editor
```
