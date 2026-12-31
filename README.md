# LfStitchGui

Desktop GUI for [LfStitch](https://github.com/LucasFoe/LfStitch), built with Go and [Wails v2](https://wails.io/).

Wraps `stitch.exe`, manages `stitch.ini`, streams live logs, and provides tabbed zoom/pan previews of input frames (including `w*` reference frame detection) and all generated stitched outputs.

## Requirements

- Go 1.26+
- Node.js / npm
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation)
- `stitch.exe` from [LfStitch](https://github.com/LucasFoe/LfStitch) (placed next to `stitch-gui.exe`, or in `F:\Programs\stitch`)

## Build & Deploy

```powershell
# Build with Wails
wails build -tags native_webview2loader

# Build and deploy to F:\Programs\stitch
.\deploy.ps1 -Build
```

## Development

```powershell
wails dev
```

## License

MIT
