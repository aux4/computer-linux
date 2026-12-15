#### Description

Clipboard commands for the X11 `CLIPBOARD` selection: `copy`, `paste` and `clipboard read`. Text only.

Use `write --file` and `read --output` for UTF-8 or PNG files. Watch reports changes without exposing contents. Write and clear respect the stop switch.

#### Usage

```bash
aux4 computer linux clipboard <copy|paste|read|formats|clear|watch|write> [options]
```

#### Example

```bash
aux4 computer linux clipboard read
```

```json
{"text":"hello"}
```
