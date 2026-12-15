#### Description

Locate a same-size image template or OCR text. Returns image coordinates.

#### Usage

```bash
aux4 computer linux screen find [--image <value>] [--text <value>] [--input <value>] [--threshold <value>]
```

- `--image`  Template PNG or JPEG.
- `--text`  Text to use.
- `--input`  Optional source PNG or JPEG instead of a live capture.
- `--threshold`  Minimum image similarity, greater than zero and up to 1. Default 0.98.
