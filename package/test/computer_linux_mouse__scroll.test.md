# aux4 computer linux mouse scroll

## mode decision (dry run)

### should scroll in the background by default

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer linux mouse scroll --dy=-200 --app mousepad | jq -c '{dy, mode}'
```

```expect
{"dy":-200,"mode":"background"}
```

## argument validation

### should reject a non-numeric delta

```execute
aux4 computer linux mouse scroll --dy lots
```

```error:partial
Invalid --dy 'lots'*?
```

## scroll at the pointer

### should scroll down by default

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer linux mouse scroll --format json | jq -c '{dy, mode}'
```

```expect:json
{
  "dy": -200,
  "mode": "foreground"
}
```

### should scroll up by the requested distance

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer linux mouse scroll --format json --direction up --dy 350 | jq -c '{dy, mode}'
```

```expect:json
{
  "dy": 350,
  "mode": "foreground"
}
```

### should keep horizontal scrolling horizontal

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer linux mouse scroll --format json --dx 50 | jq -c '{dy, mode}'
```

```expect:json
{
  "dy": 0,
  "mode": "foreground"
}
```

# aux4 computer linux mouse scroll

## should route scroll to the platform in dry-run mode

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer linux mouse scroll up | jq '.dy == 200 and .mode == "foreground"'
```

```expect
true
```

## should default to down under the pointer

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer linux mouse scroll | jq '.dy == -200 and .mode == "foreground"'
```

```expect
true
```
