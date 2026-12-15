#### Description

Stream changed PNG frames as base64 JSON Lines. The first frame is always emitted.

#### Usage

```bash
aux4 computer linux screen stream [--region <value>] [--interval <value>] [--timeout <value>] [--limit <value>]
```

- `--region`  Fixed display region x,y,width,height in points. Implies screen observation.
- `--interval`  Delay between checks, such as 250ms.
- `--timeout`  Duration such as 5s. Verification defaults to 5s.
- `--limit`  Stop after emitting this many events.
