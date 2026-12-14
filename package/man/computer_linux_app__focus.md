#### Description

Activates the app's front window (restoring it if minimized). Foreground by nature: `"mode":"foreground"`. Most commands
don't need it: they act on a background app with `--app`.

With `--format interactive`, successful actions on an app include the updated `state` when available. If `stateNote` appears, inspect the app before continuing. Use `--format json` for the original receipt.

#### Usage

```bash
aux4 computer linux app focus <app>
```

--app   App name, window class or pid

#### Example

```bash
aux4 computer linux app focus galculator
```

```json
{"app":"Galculator","focused":"Galculator","mode":"foreground","success":true}
```
