# aux4 computer linux mouse drag

## real input

### should always drag with the real pointer

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer linux mouse drag --x 10 --y 20 --toX 100 --toY 20 | jq -c '{mode, from, to}'
```

```expect
{"mode":"foreground","from":{"x":10,"y":20},"to":{"x":100,"y":20}}
```

### should reject a missing end point

```execute
aux4 computer linux mouse drag --x 10 --y 20 --toX 100 --toY nope
```

```error:partial
Invalid --toY 'nope'*?
```

# aux4 computer linux mouse drag

## should route drag to the platform in dry-run mode

```execute
AUX4_COMPUTER_DRY_RUN=1 aux4 computer linux mouse drag --x 10 --y 20 --toX 100 --toY 200 | jq '.from.x == 10 and .from.y == 20 and .to.x == 100 and .to.y == 200'
```

```expect
true
```
