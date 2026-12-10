# Live Diplomacy test

With the local Compose stack running, run from the repository root:

```powershell
node tools/watch-solo.cjs
```

This opens Edge and plays a fresh standard game through the real seat and
operator pages. It checks adjudication and a solo finish; it does not record
video or change existing games. Close the browser tab to end the run after
success or failure.

- Add `--step` to advance at your own pace with Enter in the terminal.
- Add `--headless` for unattended verification without visual pauses.

Requires Node.js, Playwright, and Edge. The runner can use Playwright bundled
with the Codex Node runtime. For a standalone Node installation, install a
local copy with `npm install --prefix .local playwright`, then set
`$env:NODE_PATH = "$PWD/.local/node_modules"` before launching the test.
