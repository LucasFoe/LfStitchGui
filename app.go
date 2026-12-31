package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	refFrameRe = regexp.MustCompile(`(?i)^w\d+\.(tif|tiff|jpg|jpeg|png|bmp)$`)
	imgExtSet  = map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true,
		".tif": true, ".tiff": true, ".bmp": true, ".webp": true,
	}
)

// App holds application state and Wails-bound methods.
type App struct {
	ctx     context.Context
	baseDir string
	exePath string
	iniPath string

	mu     sync.Mutex
	cancel context.CancelFunc
	run    bool
}

// AppInfo describes the discovered stitch.exe installation and config paths.
type AppInfo struct {
	BaseDir  string `json:"baseDir"`
	ExePath  string `json:"exePath"`
	ExeFound bool   `json:"exeFound"`
	IniPath  string `json:"iniPath"`
}

// StitchOptions mirrors [OPTIONS] in stitch.ini.
type StitchOptions struct {
	ImgDir              string  `json:"imgDir"`
	OutDir              string  `json:"outDir"`
	FinalMegapix        float64 `json:"finalMegapix"`
	ConfidenceThreshold float64 `json:"confidenceThreshold"`
	Output              string  `json:"output"`
	FixBorder           bool    `json:"fixBorder"`
	Detector            string  `json:"detector"`
	CorrectGradient     bool    `json:"correctGradient"`
	BgWhiteBalance      bool    `json:"bgWhiteBalance"`
	Defringe            bool    `json:"defringe"`
	VignetteCorrection  bool    `json:"vignetteCorrection"`
	LocalContrast       bool    `json:"localContrast"`
	Denoise             bool    `json:"denoise"`
}

// InputFile describes a file found in the input directory.
type InputFile struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	IsRef bool   `json:"isRef"`
}

// OutputFile describes a generated stitched panorama variant.
type OutputFile struct {
	Label string `json:"label"`
	Name  string `json:"name"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
}

// RunResult is returned and emitted when stitch.exe finishes.
type RunResult struct {
	Success    bool         `json:"success"`
	Cancelled  bool         `json:"cancelled"`
	ExitCode   int          `json:"exitCode"`
	Error      string       `json:"error"`
	DurationMs int64        `json:"durationMs"`
	Command    string       `json:"command"`
	Outputs    []OutputFile `json:"outputs"`
}

func defaultStitchOptions() StitchOptions {
	return StitchOptions{
		ImgDir:              "img",
		OutDir:              "result",
		FinalMegapix:        5.0,
		ConfidenceThreshold: 0.5,
		Output:              "output",
		FixBorder:           true,
		Detector:            "sift",
		CorrectGradient:     true,
		BgWhiteBalance:      false,
		Defringe:            false,
		VignetteCorrection:  false,
		LocalContrast:       false,
		Denoise:             false,
	}
}

func NewApp() *App {
	a := &App{}
	a.resolvePaths()
	return a
}

func (a *App) resolvePaths() {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Dir(exe))
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, cwd)
	}
	// Standard deploy and dev fallback locations.
	candidates = append(candidates,
		`F:\Programs\stitch`,
		`F:\PythonProjects\LfStitch\dist`,
	)

	for _, dir := range candidates {
		exe := filepath.Join(dir, "stitch.exe")
		if info, err := os.Stat(exe); err == nil && !info.IsDir() {
			a.baseDir = dir
			a.exePath = exe
			a.iniPath = filepath.Join(dir, "stitch.ini")
			return
		}
	}

	if exe, err := os.Executable(); err == nil {
		a.baseDir = filepath.Dir(exe)
	} else {
		a.baseDir = "."
	}
	a.exePath = filepath.Join(a.baseDir, "stitch.exe")
	a.iniPath = filepath.Join(a.baseDir, "stitch.ini")
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {
	a.StopStitch()
}

// GetAppInfo returns discovered paths and executable status.
func (a *App) GetAppInfo() AppInfo {
	a.resolvePaths()
	_, err := os.Stat(a.exePath)
	return AppInfo{
		BaseDir:  a.baseDir,
		ExePath:  a.exePath,
		ExeFound: err == nil,
		IniPath:  a.iniPath,
	}
}

// LoadOptions loads stitch.ini from baseDir (falling back to defaults).
func (a *App) LoadOptions() (StitchOptions, error) {
	a.resolvePaths()
	if _, err := os.Stat(a.iniPath); err != nil {
		return defaultStitchOptions(), nil
	}
	return readStitchINI(a.iniPath)
}

// LoadedINI holds options loaded from a user-selected INI file.
type LoadedINI struct {
	Options StitchOptions `json:"options"`
	Path    string        `json:"path"`
}

// LoadOptionsFromFile opens a file dialog to load an arbitrary stitch.ini.
func (a *App) LoadOptionsFromFile() (*LoadedINI, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Load stitch.ini",
		DefaultDirectory: a.baseDir,
		Filters: []runtime.FileFilter{
			{DisplayName: "INI files (*.ini)", Pattern: "*.ini"},
			{DisplayName: "All files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return nil, err
	}
	opts, err := readStitchINI(path)
	if err != nil {
		return nil, err
	}
	return &LoadedINI{Options: opts, Path: path}, nil
}

// SaveOptions writes stitch.ini to baseDir.
func (a *App) SaveOptions(opts StitchOptions) (string, error) {
	a.resolvePaths()
	if err := writeStitchINI(a.iniPath, opts); err != nil {
		return "", err
	}
	return a.iniPath, nil
}

// ResolvePath resolves relative paths against baseDir (matching stitch.exe cwd).
func (a *App) ResolvePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Clean(filepath.Join(a.baseDir, p))
}

// BrowseInputDir opens a folder picker for the input images directory.
func (a *App) BrowseInputDir(current string) string {
	start := a.ResolvePath(current)
	if start == "" {
		start = a.baseDir
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Select input image folder",
		DefaultDirectory: start,
	})
	if err != nil || dir == "" {
		return current
	}
	return dir
}

// BrowseOutputDir opens a folder picker for the output directory.
func (a *App) BrowseOutputDir(current string) string {
	start := a.ResolvePath(current)
	if start == "" {
		start = a.baseDir
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Select output folder",
		DefaultDirectory: start,
	})
	if err != nil || dir == "" {
		return current
	}
	return dir
}

// ListInputFiles scans the input directory (natural sort, detecting w* ref frames).
func (a *App) ListInputFiles(dir string) ([]InputFile, error) {
	resolved := a.ResolvePath(dir)
	if resolved == "" {
		return []InputFile{}, nil
	}
	entries, err := os.ReadDir(resolved)
	if err != nil {
		return nil, err
	}
	files := make([]InputFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if !imgExtSet[ext] {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, InputFile{
			Name:  name,
			Path:  filepath.Join(resolved, name),
			Size:  info.Size(),
			IsRef: refFrameRe.MatchString(name),
		})
	}
	sort.Slice(files, func(i, j int) bool {
		return naturalLess(files[i].Name, files[j].Name)
	})
	return files, nil
}

// ListOutputFiles discovers all known output files written by stitch.exe for opts.
func (a *App) ListOutputFiles(outDir, baseName string) []OutputFile {
	resolved := a.ResolvePath(outDir)
	if resolved == "" {
		return []OutputFile{}
	}
	if strings.TrimSpace(baseName) == "" {
		baseName = "output"
	}
	pfx := baseName
	if baseName == "output" {
		pfx = "out"
	}
	candidates := []struct {
		label string
		name  string
	}{
		{"Raw", baseName + ".jpg"},
		{"Fixed", baseName + "fixed.jpg"},
		{"RGB Div", baseName + "_rgb_division.jpg"},
		{"RGB Div Fixed", pfx + "_rgbdiv_fixed.jpg"},
		{"Poly 2D", baseName + "_poly2d.jpg"},
		{"Poly 2D Fixed", pfx + "_poly2d_fixed.jpg"},
		{"Poly 3D", baseName + "_poly3d.jpg"},
		{"Poly 3D Fixed", pfx + "_poly3d_fixed.jpg"},
	}
	out := make([]OutputFile, 0, len(candidates))
	for _, c := range candidates {
		full := filepath.Join(resolved, c.name)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			out = append(out, OutputFile{
				Label: c.label,
				Name:  c.name,
				Path:  full,
				Size:  info.Size(),
			})
		}
	}
	return out
}

// OpenInExplorer opens a file (selected) or folder in Windows Explorer.
func (a *App) OpenInExplorer(path string) error {
	resolved := a.ResolvePath(path)
	if resolved == "" {
		return fmt.Errorf("empty path")
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return exec.Command("explorer", resolved).Start()
	}
	return exec.Command("explorer", "/select,", resolved).Start()
}

// OpenExternal opens a file with its default Windows application.
func (a *App) OpenExternal(path string) error {
	resolved := a.ResolvePath(path)
	if resolved == "" {
		return fmt.Errorf("empty path")
	}
	return exec.Command("cmd", "/c", "start", "", resolved).Start()
}

// RunStitch writes stitch.ini and executes stitch.exe, streaming logs via events.
func (a *App) RunStitch(opts StitchOptions) (RunResult, error) {
	a.mu.Lock()
	if a.run {
		a.mu.Unlock()
		return RunResult{}, fmt.Errorf("stitch is already running")
	}
	a.resolvePaths()
	if _, err := os.Stat(a.exePath); err != nil {
		a.mu.Unlock()
		return RunResult{Error: "stitch.exe not found at " + a.exePath}, err
	}
	if err := writeStitchINI(a.iniPath, opts); err != nil {
		a.mu.Unlock()
		return RunResult{Error: "failed to write stitch.ini: " + err.Error()}, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.run = true
	a.mu.Unlock()

	defer func() {
		a.mu.Lock()
		a.run = false
		a.cancel = nil
		a.mu.Unlock()
	}()

	start := time.Now()
	cmd := exec.CommandContext(ctx, a.exePath)
	cmd.Dir = a.baseDir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return RunResult{Error: err.Error()}, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return RunResult{Error: err.Error()}, err
	}

	cmdStr := fmt.Sprintf(`"%s"  (cwd: %s)`, a.exePath, a.baseDir)
	runtime.EventsEmit(a.ctx, "stitch:log", ">>> "+cmdStr)

	if err := cmd.Start(); err != nil {
		return RunResult{Error: err.Error(), Command: cmdStr}, err
	}

	var wg sync.WaitGroup
	stream := func(r io.Reader) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			runtime.EventsEmit(a.ctx, "stitch:log", sc.Text())
		}
	}
	wg.Add(2)
	go stream(stdout)
	go stream(stderr)

	waitErr := cmd.Wait()
	wg.Wait()

	res := RunResult{
		DurationMs: time.Since(start).Milliseconds(),
		Command:    cmdStr,
		Outputs:    a.ListOutputFiles(opts.OutDir, opts.Output),
	}

	if ctx.Err() == context.Canceled {
		res.Cancelled = true
		res.Error = "Cancelled by user"
		runtime.EventsEmit(a.ctx, "stitch:log", ">>> Cancelled.")
	} else if waitErr != nil {
		if ee, ok := waitErr.(*exec.ExitError); ok {
			res.ExitCode = ee.ExitCode()
		} else {
			res.ExitCode = -1
		}
		res.Error = waitErr.Error()
		runtime.EventsEmit(a.ctx, "stitch:log", fmt.Sprintf(">>> Exited with error: %v", waitErr))
	} else {
		res.Success = true
		runtime.EventsEmit(a.ctx, "stitch:log", fmt.Sprintf(">>> Done in %.1fs (%d output files)", float64(res.DurationMs)/1000.0, len(res.Outputs)))
	}

	runtime.EventsEmit(a.ctx, "stitch:done", res)
	return res, nil
}

// StopStitch terminates a running stitch.exe process.
func (a *App) StopStitch() {
	a.mu.Lock()
	cancel := a.cancel
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// StatPath resolves a dropped path to its directory (empty string if invalid).
func (a *App) StatPath(p string) string {
	info, err := os.Stat(p)
	if err != nil {
		return ""
	}
	if info.IsDir() {
		return filepath.Clean(p)
	}
	return filepath.Dir(filepath.Clean(p))
}

func naturalLess(a, b string) bool {
	ia, ib := 0, 0
	ra, rb := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	for ia < len(ra) && ib < len(rb) {
		da, db := unicode.IsDigit(ra[ia]), unicode.IsDigit(rb[ib])
		if da && db {
			ja := ia
			for ja < len(ra) && unicode.IsDigit(ra[ja]) {
				ja++
			}
			jb := ib
			for jb < len(rb) && unicode.IsDigit(rb[jb]) {
				jb++
			}
			na, errA := strconv.ParseUint(string(ra[ia:ja]), 10, 64)
			nb, errB := strconv.ParseUint(string(rb[ib:jb]), 10, 64)
			if errA == nil && errB == nil && na != nb {
				return na < nb
			}
			ia, ib = ja, jb
			continue
		}
		if ra[ia] != rb[ib] {
			return ra[ia] < rb[ib]
		}
		ia++
		ib++
	}
	return len(ra) < len(rb)
}
