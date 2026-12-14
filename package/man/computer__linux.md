#### Description

Computer-use on Linux. Every command prints one JSON object on stdout; failures print a JSON error on stderr
and exit `1`.

- **Seeing** — `screen capture` (with numbered element marks via `--annotate`), `screen ocr` (Tesseract), `state`, `element read`,
  `element find`, `wait`, `menu list`, `dialog read`, `screen list`, `mouse cursor`, `app list`, `window list`, `window list`
- **Acting in the background** through the AT-SPI accessibility bus — `mouse click`, `keyboard type`, `element select`, `element set`, `menu click --path`,
  `dialog click --button`, `keyboard shortcut --app`, `mouse scroll`, `clipboard copy`/`paste`, `window ...`, `app hide`, `app unhide`, `app open`
- **Real input** through XTEST when needed — `mouse move`, `mouse drag`, double/right clicks, system-wide shortcuts, and the
  foreground fallback of every action
- **Safety** — every input or state change goes to the shared action log and is refused while the shared stop
  switch is on (`stop`, `resume`, `log`)
- **Provider info** — `provider info` (contract version, session type, capabilities, permissions) and `provider notes` (platform notes
  for agents)

X11 sessions get everything. On Wayland (no `DISPLAY`) the accessibility commands still work, and screen capture,
input and window management return an error with `"unsupported": true`.

#### Usage

```bash
aux4 computer linux <command> [options]
```

#### Example

```bash
aux4 computer linux provider info | jq .capabilities
```

```json
{"accessibility":true,"annotate":true,"background":true,"clipboard":true,"dialogs":true,"input":true,"menus":true,"ocr":true,"ocrScreen":true,"screenshot":true,"windows":true}
```
