#### Description

Pass one executable and a JSON string array of arguments. No shell is implied. Returns the new PID and disconnects standard streams.

#### Usage

```bash
aux4 computer linux process start --command <value> [--args <value>]
```

- `--command`  Executable name or path, run without a shell.
- `--args`  JSON array of strings.

#### Example

```bash
aux4 computer linux process start --command aux4 --args '["--help"]'
```
