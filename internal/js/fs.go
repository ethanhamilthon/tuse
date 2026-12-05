package js

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	_ "golang.org/x/image/webp"

	"tusev3/internal/entities"
)

const (
	maxImageBytes = 2 << 20
	maxImageSide  = 3000
	sniffBytes    = 512
	binaryMime    = "application/octet-stream"
	imagePrefix   = "image/"
)

var imageMimes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

func readFile(path string) (string, *entities.Attachment, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	header, err := r.Peek(sniffBytes)
	if err != nil && err != io.EOF {
		return "", nil, err
	}
	mime := http.DetectContentType(header)
	if slices.Contains(imageMimes, mime) {
		a, err := readImage(r, mime)
		return "", a, err
	}
	if strings.HasPrefix(mime, imagePrefix) || mime == binaryMime {
		return "", nil, fmt.Errorf("unsupported binary file (%s)", mime)
	}
	b, err := io.ReadAll(r)
	return string(b), nil, err
}

func readImage(r io.Reader, mime string) (*entities.Attachment, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxImageBytes {
		return nil, errors.New("image exceeds 2 MiB")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("cannot read image dimensions: %w", err)
	}
	if max(cfg.Width, cfg.Height) > maxImageSide {
		return nil, fmt.Errorf("image is %dx%d; longest side must not exceed %d pixels", cfg.Width, cfg.Height, maxImageSide)
	}
	return &entities.Attachment{Mime: mime, Data: base64.StdEncoding.EncodeToString(b)}, nil
}

func ReadImage(path string) (entities.Attachment, error) {
	_, a, err := readFile(path)
	if err == nil && a == nil {
		err = errors.New("not an image")
	}
	if err != nil {
		return entities.Attachment{}, err
	}
	return *a, nil
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func editFile(path string, edits []map[string]string) ([]entities.DiffLine, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	diff := []entities.DiffLine{}
	text := string(b)
	for i, e := range edits {
		old := e["old"]
		switch n := strings.Count(text, old); {
		case old == "":
			return nil, fmt.Errorf("edit %d: old is empty", i)
		case n == 0:
			return nil, fmt.Errorf("edit %d: old not found in %s", i, path)
		case n > 1:
			return nil, fmt.Errorf("edit %d: old found %d times in %s, add more context", i, n, path)
		}
		before, after, _ := strings.Cut(text, old)
		diff = append(diff, entities.Diff(strings.Count(before, "\n")+1, old, e["new"])...)
		text = before + e["new"] + after
	}
	return diff, os.WriteFile(path, []byte(text), 0o644)
}

func appendFile(path, content string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("not a regular file")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	_, writeErr := f.WriteString(content)
	return errors.Join(writeErr, f.Close())
}

func removeFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New("refusing to remove a directory")
	}
	return os.Remove(path)
}
