#### Description

Start sampling a view in memory. Expires after 30m by default.

A session shares the latest sample in memory. If omitted, the session name is `default`. Pause discards the view. Stop ends observation. The automation stop switch is independent.

#### Usage

```bash
aux4 computer linux session start [--name <value>] [--app <value>] [--region <value>] [--source <value>] [--interval <value>] [--timeout <value>]
```

- `--name`  Session name, using letters, digits, _ or -.
- `--app`  Target app. Defaults to the frontmost app for accessibility.
- `--region`  Fixed display region x,y,width,height in points. Implies screen observation.
- `--source`  Observe accessibility state (ax) or screen pixels (screen).
- `--interval`  Delay between checks, such as 250ms.
- `--timeout`  Stop after this duration.

#### Example

```bash
aux4 computer linux session start editor --app Editor --timeout 10m
```

- `--control`  Set true to accept foreground input and pause on physical takeover. Requires native monitoring.
