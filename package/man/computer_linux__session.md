#### Description

Share observations or opt into a control session with `--control true`. Physical input pauses the session. Press Escape twice within 600 ms to stop automation.

A session shares the latest sample in memory. If omitted, the session name is `default`. Pause discards the view. Stop ends observation. The automation stop switch is independent.

#### Usage

```bash
aux4 computer linux session <start|list|snapshot|info|pause|resume|stop|execute> [options]
```

#### Example

```bash
aux4 computer linux session start editor --app Editor
```
