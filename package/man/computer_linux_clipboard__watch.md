#### Description

Watch for clipboard changes without printing contents.

#### Usage

```bash
aux4 computer linux clipboard watch [--interval <value>] [--timeout <value>] [--limit <value>]
```

- `--interval`  Delay between checks, such as 250ms.
- `--timeout`  Duration such as 5s. Verification defaults to 5s.
- `--limit`  Stop after emitting this many events.
