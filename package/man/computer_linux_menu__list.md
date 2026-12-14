#### Description

List the menu bar and its items. List the menu bar without activating a menu item. Use `menu click` to choose an item.

#### Usage

```bash
aux4 computer linux menu list [--app <value>] [--depth <value>]
```

- `--app`  App name, WM_CLASS, process name or pid (default: the frontmost app).
- `--depth`  Menu levels to list.

#### Example

```bash
aux4 computer linux menu list --app Editor --depth 2
```
