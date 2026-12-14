# 2.0.0

Install version 2 of the core and the platform provider together. The CLI now groups actions by their target.
Use `app list`, `window list`, `element find`, `mouse click`, `keyboard type`, `menu click` and `dialog click`.
The former flat names have been removed. The shared `state`, `wait`, `stop`, `resume` and `log` commands remain at the root.

- Capture a display or region with `screen capture` and save it to a file, the clipboard or both.
- Scroll at the pointer with `mouse scroll` or `mouse scroll up`.
- Manage local processes by PID with `process`. Use `process suspend` to pause a process.
- Check compatibility with `provider info`. Providers must speak contract 2.
