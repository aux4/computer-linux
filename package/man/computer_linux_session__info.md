#### Description

Show the target, sample number and status.

A session shares the latest sample in memory. If omitted, the session name is `default`. Pause discards the view. Stop ends observation. The automation stop switch is independent.

#### Usage

```bash
aux4 computer linux session info [--name <value>]
```

- `--name`  Session name, using letters, digits, _ or -.

#### Example

```bash
aux4 computer linux session info editor
```
