#### Description

Request a normal exit using SIGTERM or Windows WM_CLOSE. A Windows process without a window may refuse. Check with `process wait`.

#### Usage

```bash
aux4 computer linux process terminate --pid <value>
```

- `--pid`  Explicit positive process ID.

#### Example

```bash
aux4 computer linux process terminate --pid 1234
```
