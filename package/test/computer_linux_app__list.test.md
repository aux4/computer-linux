# aux4 computer linux app list

## listing

### should return a list of apps

```execute
env -u DISPLAY -u WAYLAND_DISPLAY aux4 computer linux app list | jq -c '.apps | type'
```

```expect
"array"
```
