package onnx

import (
	"archive/tar"
	"compress/bzip2"
	"context"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/engines/onnx/modelstore"
)

// extraPath is where a model's extra file from url is kept.
func extraPath(dir, url string) string { return filepath.Join(dir, path.Base(url)) }

// fetchExtra downloads a single file unless it is already there.
func fetchExtra(ctx context.Context, dir, url string, log engines.Logger) error {
	dst := extraPath(dir, url)
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	resp, err := get(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	tmp := dst + ".partial"
	body := &progressReader{r: resp.Body, total: resp.ContentLength, label: "Downloading " + path.Base(url), log: log}
	if err := modelstore.WriteFile(tmp, body); err != nil {
		os.Remove(tmp)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	return os.Rename(tmp, dst)
}

// get starts a download, failing on anything but 200 OK.
func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("download %s: %s", path.Base(url), resp.Status)
	}
	return resp, nil
}

// fetch downloads and unpacks a model package into dir/<id>, unless it
// is already there, along with the extra files it needs. Unpacking goes
// to a temporary folder that is renamed when complete, so an
// interrupted download never looks installed.
func fetch(ctx context.Context, dir string, m model, log engines.Logger) (string, error) {
	if !filepath.IsLocal(m.ID) || filepath.Base(m.ID) != m.ID || m.ID == "." {
		return "", fmt.Errorf("invalid model name %q", m.ID)
	}
	for _, url := range m.Extra {
		if err := fetchExtra(ctx, dir, url, log); err != nil {
			return "", err
		}
	}
	dst := filepath.Join(dir, m.ID)
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(dir, ".partial-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if m.Repo != "" {
		err = fetchFiles(ctx, tmp, m, log)
	} else {
		err = fetchArchive(ctx, tmp, m, log)
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return "", err
	}
	log(m.Label + " is ready.")
	return dst, nil
}

func fetchArchive(ctx context.Context, tmp string, m model, log engines.Logger) error {
	resp, err := get(ctx, m.url())
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body := &progressReader{r: resp.Body, total: resp.ContentLength, label: "Downloading " + m.Label, log: log}
	tr := tar.NewReader(bzip2.NewReader(body))
	if err := modelstore.Unpack(tmp, tr, m.keep); err != nil {
		return fmt.Errorf("unpack %s: %w", m.ID, err)
	}
	return nil
}

// fetchFiles downloads a package published as separate files.
func fetchFiles(ctx context.Context, tmp string, m model, log engines.Logger) error {
	for i, file := range m.Files {
		resp, err := get(ctx, m.fileURL(file))
		if err != nil {
			return err
		}
		label := fmt.Sprintf("Downloading %s (%d of %d)", m.Label, i+1, len(m.Files))
		err = modelstore.WriteFile(filepath.Join(tmp, file), &progressReader{r: resp.Body, total: resp.ContentLength, label: label, log: log})
		resp.Body.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
