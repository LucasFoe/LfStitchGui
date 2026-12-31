package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// readStitchINI parses [OPTIONS] from a stitch.ini file into StitchOptions.
func readStitchINI(path string) (StitchOptions, error) {
	opts := defaultStitchOptions()
	f, err := os.Open(path)
	if err != nil {
		return opts, err
	}
	defer f.Close()

	section := ""
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToUpper(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		if section != "OPTIONS" {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		val := strings.TrimSpace(line[idx+1:])
		// Strip accidental trailing "/exit" style junk if present in bools
		switch key {
		case "img_dir":
			if val != "" {
				opts.ImgDir = val
			}
		case "out_dir":
			if val != "" {
				opts.OutDir = val
			}
		case "output":
			if val != "" {
				opts.Output = val
			}
		case "detector":
			d := strings.ToLower(val)
			if d == "sift" || d == "orb" || d == "akaze" {
				opts.Detector = d
			}
		case "final_megapix":
			if v, err := strconv.ParseFloat(val, 64); err == nil {
				opts.FinalMegapix = v
			}
		case "confidence_threshold":
			if v, err := strconv.ParseFloat(val, 64); err == nil {
				opts.ConfidenceThreshold = v
			}
		case "fixborder":
			if b, ok := parseINIBool(val); ok {
				opts.FixBorder = b
			}
		case "correct_gradient":
			if b, ok := parseINIBool(val); ok {
				opts.CorrectGradient = b
			}
		case "bg_white_balance":
			if b, ok := parseINIBool(val); ok {
				opts.BgWhiteBalance = b
			}
		case "defringe":
			if b, ok := parseINIBool(val); ok {
				opts.Defringe = b
			}
		case "vignette_correction":
			if b, ok := parseINIBool(val); ok {
				opts.VignetteCorrection = b
			}
		case "local_contrast":
			if b, ok := parseINIBool(val); ok {
				opts.LocalContrast = b
			}
		case "denoise":
			if b, ok := parseINIBool(val); ok {
				opts.Denoise = b
			}
		}
	}
	return opts, scanner.Err()
}

func parseINIBool(val string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "true", "1", "yes", "on":
		return true, true
	case "false", "0", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func boolStr(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

func writeStitchINI(path string, opts StitchOptions) error {
	if strings.TrimSpace(opts.Output) == "" {
		opts.Output = "output"
	}
	if opts.Detector == "" {
		opts.Detector = "sift"
	}
	content := fmt.Sprintf(`[OPTIONS]
img_dir = %s
out_dir = %s
final_megapix = %s
confidence_threshold = %s
output = %s
fixborder = %s
detector = %s
correct_gradient = %s
bg_white_balance = %s
defringe = %s
vignette_correction = %s
local_contrast = %s
denoise = %s
`,
		opts.ImgDir,
		opts.OutDir,
		strconv.FormatFloat(opts.FinalMegapix, 'f', -1, 64),
		strconv.FormatFloat(opts.ConfidenceThreshold, 'f', -1, 64),
		opts.Output,
		boolStr(opts.FixBorder),
		opts.Detector,
		boolStr(opts.CorrectGradient),
		boolStr(opts.BgWhiteBalance),
		boolStr(opts.Defringe),
		boolStr(opts.VignetteCorrection),
		boolStr(opts.LocalContrast),
		boolStr(opts.Denoise),
	)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
