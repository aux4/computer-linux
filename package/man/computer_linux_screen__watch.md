#### Description

Stream pixel changes as JSON Lines without retaining screenshots.

The first sample establishes the baseline. Subsequent changes emit JSON Lines. Sampling may miss transient changes. Use Ctrl+C, --timeout or --limit to end a watch. Each event reports the old and new image hashes. Temporary frames are deleted.

#### Usage

```bash
aux4 computer linux screen watch [--app <value>] [--region <value>] [--interval <value>] [--timeout <value>] [--limit <value>]
```

- `--app`  Target app. Defaults to the frontmost app for accessibility.
- `--region`  Fixed display region x,y,width,height in points. Implies screen observation.
- `--interval`  Delay between checks, such as 250ms.
- `--timeout`  Stop after this duration.
- `--limit`  Stop after emitting this many events.

#### Example

```bash
aux4 computer linux screen watch --region 10,20,400,300 --timeout 10s
```
