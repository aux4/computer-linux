# aux4 computer linux window list

## a missing app

### should fail with a JSON error

```execute
aux4 computer linux window list ThisAppDoesNotExist12345
```

```error:partial
App not running*?
```


# aux4 computer linux window list

## Wayland

### should not be supported without X11

```execute
env -u DISPLAY WAYLAND_DISPLAY=wayland-0 aux4 computer linux window list 2>&1 | jq -c '{unsupported, command, session}'
```

```expect
{"unsupported":true,"command":"windows","session":"wayland"}
```
