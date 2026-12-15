#### Description

Stream changes as JSON Lines until interrupted or a limit is reached.

The first sample establishes the baseline. Subsequent changes emit JSON Lines. Sampling may miss transient changes. Use Ctrl+C, --timeout or --limit to end a watch.

#### Usage

```bash
aux4 computer linux watch [--app <value>] [--region <value>] [--source <value>] [--session <value>] [--interval <value>] [--timeout <value>] [--limit <value>]
```

- `--app`  Target app. Defaults to the frontmost app for accessibility.
- `--region`  Fixed display region x,y,width,height in points. Implies screen observation.
- `--source`  Observe accessibility state (ax) or screen pixels (screen).
- `--session`  Read samples from this named session instead of polling the provider.
- `--interval`  Delay between checks, such as 250ms.
- `--timeout`  Stop after this duration.
- `--limit`  Stop after emitting this many events.

#### Example

```bash
aux4 computer linux watch --app Editor --timeout 5s
```
