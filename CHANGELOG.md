# Changelog

## 0.1.2
- The product is keyburst everywhere: the exe is `keyburst.exe`, and the window classes, titles and badges no longer carry the old prefix. Older `lumio-keyburst` downloads still work, and the README says so.
- Release assets use consistent lowercase names (`keyburst-<version>-windows-amd64.zip` and `-arm64.zip`) plus a `SHA256SUMS.txt` written with LF endings, so `sha256sum -c` passes.
- README: one install path instead of two, numbered start steps, screenshots from the real particle renderer, copyright and footer attributed to Lumiocraft.

## 0.1.1
- Restyle to the warm palette: particle colors are now pink, amber, leaf green, butter, coral and peach (lavender, mint and sky removed), and the README demo window uses warm charcoal with cream text. No blue, purple or teal hues, no gradients.
- Removed the per-particle halo from the renderer: particles now draw their core shape only (antialiased edge, no glow).

## 0.1.0
- First release: hearts, stars and sparkles on every keypress, tray app, startup toggle.
