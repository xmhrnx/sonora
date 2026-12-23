package python

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/paths"
)

// PersonaPlex pins torch < 2.5, which predates Blackwell. NVIDIA's
// installation notes recommend a newer CUDA wheel on those GPUs.
func (e *Engine) cudaInstallArgs(ctx context.Context, log engines.Logger) []string {
	if e.m.ID != "personaplex" || runtime.GOARCH != "amd64" || (runtime.GOOS != "windows" && runtime.GOOS != "linux") {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=index,uuid,compute_cap,driver_version", "--format=csv,noheader,nounits")
	paths.HideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	visible := "0"
	if devices, ok := os.LookupEnv("CUDA_VISIBLE_DEVICES"); ok {
		visible, _, _ = strings.Cut(devices, ",")
	}
	backend := blackwellBackend(string(out), strings.TrimSpace(visible))
	if backend == "" {
		return nil
	}
	log("Installing PyTorch for NVIDIA Blackwell (" + backend + ")…")
	return []string{"--torch-backend", backend, "--overrides", filepath.Join(e.m.Dir, "blackwell.txt")}
}

func blackwellBackend(report, visible string) string {
	for line := range strings.SplitSeq(report, "\n") {
		fields := strings.Split(line, ",")
		if len(fields) != 4 {
			continue
		}
		if strings.TrimSpace(fields[0]) != visible && strings.TrimSpace(fields[1]) != visible {
			continue
		}
		switch strings.TrimSpace(fields[2]) {
		case "10.0", "10.3", "12.0", "12.1":
			major, _, _ := strings.Cut(strings.TrimSpace(fields[3]), ".")
			driver, err := strconv.Atoi(major)
			if err != nil {
				return ""
			}
			if driver >= 580 {
				return "cu130"
			}
			// CUDA 12.8 supports Blackwell on pre-CUDA 13 drivers.
			return "cu128"
		}
	}
	return ""
}
