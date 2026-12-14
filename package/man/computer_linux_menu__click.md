#### Description

Choose a menu item by path. Use the full menu path from `menu list`. This action respects the stop switch.

#### Usage

```bash
aux4 computer linux menu click [--app <value>] --path <value> [--depth <value>] [--mode <value>] [--format <value>]
```

- `--app`  App name, WM_CLASS, process name or pid (default: the frontmost app).
- `--path`  Menu item path, for example File > Save.
- `--depth`  Menu levels to list.
- `--mode`  auto (background, falling back to real input), background (error instead of falling back) or foreground (real input).
- `--format`  Return JSON directly or use interactive to include updated controls.

#### Example

```bash
aux4 computer linux menu click --app Editor --path "File > Save"
```
