#### Description

Read the current dialog, buttons and fields. Read the dialog and its available buttons. The dialog field is null when no dialog is open.

#### Usage

```bash
aux4 computer linux dialog read [--app <value>]
```

- `--app`  App to check (default: the frontmost app, then every app).

#### Example

```bash
aux4 computer linux dialog read --app Editor
```
