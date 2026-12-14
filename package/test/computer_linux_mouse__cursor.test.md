# aux4 computer linux mouse cursor

## Wayland

### should not be supported without X11

```execute
env -u DISPLAY WAYLAND_DISPLAY=wayland-0 aux4 computer linux mouse cursor 2>&1 | jq -c '{unsupported, command, session}'
```

```expect
{"unsupported":true,"command":"cursor","session":"wayland"}
```

# aux4 computer linux mouse cursor

## should show help for cursor

```execute
aux4 computer linux mouse cursor --help | head -n 1
```

```expect
cursor
```
