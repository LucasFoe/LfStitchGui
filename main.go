package main

import (
	"context"
	"embed"
	"image"
	"image/jpeg"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/tiff"
)

//go:embed all:frontend/dist
var assets embed.FS

func downscalePreview(src image.Image, maxDim int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxDim && h <= maxDim {
		return src
	}
	var nw, nh int
	if w >= h {
		nw = maxDim
		nh = h * maxDim / w
	} else {
		nh = maxDim
		nw = w * maxDim / h
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	return dst
}

func localImageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		if p == "" {
			http.Error(w, "missing path", http.StatusBadRequest)
			return
		}
		clean := filepath.Clean(p)
		ext := strings.ToLower(filepath.Ext(clean))
		info, err := os.Stat(clean)
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		switch ext {
		case ".jpg", ".jpeg", ".png", ".webp", ".bmp", ".gif":
			http.ServeFile(w, r, clean)
		case ".tif", ".tiff":
			f, err := os.Open(clean)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			defer f.Close()
			img, err := tiff.Decode(f)
			if err != nil {
				http.Error(w, "failed to decode TIFF: "+err.Error(), http.StatusInternalServerError)
				return
			}
			preview := downscalePreview(img, 1800)
			w.Header().Set("Content-Type", "image/jpeg")
			_ = jpeg.Encode(w, preview, &jpeg.Options{Quality: 85})
		default:
			http.Error(w, "unsupported preview format", http.StatusUnsupportedMediaType)
		}
	}
}

func main() {
	splash := showSplash()
	defer splash.Close()

	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "LfStitch GUI",
		Width:     1320,
		Height:    840,
		MinWidth:  980,
		MinHeight: 660,
		AssetServer: &assetserver.Options{
			Assets: assets,
			Middleware: func(next http.Handler) http.Handler {
				imgHandler := localImageHandler()
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/local-image" {
						imgHandler.ServeHTTP(w, r)
						return
					}
					next.ServeHTTP(w, r)
				})
			},
		},
		BackgroundColour: &options.RGBA{R: 15, G: 18, B: 24, A: 1},
		Windows: &windows.Options{
			Theme: windows.SystemDefault,
		},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: false,
		},
		OnStartup: app.startup,
		OnDomReady: func(ctx context.Context) {
			splash.Close()
		},
		OnShutdown: app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
