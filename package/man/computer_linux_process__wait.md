#### Description

Wait until the original PID exits, or return an error after the timeout. An absent process counts as exited.

#### Usage

```bash
aux4 computer linux process wait --pid <value> [--timeout <value>]
```

- `--pid`  Explicit positive process ID.
- `--timeout`  Maximum wait, for example 500ms or 30s.

#### Example

```bash
aux4 computer linux process wait --pid 1234 --timeout 10s
```
