package fileinput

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
	"slices"
	"strings"
	"unicode/utf8"

	_ "golang.org/x/image/webp"

	"tusev3/internal/entities"
)

const (
	maxImageBytes = 10 << 20
	maxImageSide  = 3000
	sniffBytes    = 512
)

var imageMimes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

var ErrBinary = errors.New("unsupported binary file")

func Read(path string) (string, *entities.Attachment, error) {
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
	if !strings.HasPrefix(mime, "text/") {
		return "", nil, fmt.Errorf("%w (%s)", ErrBinary, mime)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return "", nil, err
	}
	if bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b) {
		return "", nil, ErrBinary
	}
	return string(b), nil, nil
}

func readImage(r io.Reader, mime string) (*entities.Attachment, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxImageBytes {
		return nil, fmt.Errorf("image exceeds %d MiB", maxImageBytes>>20)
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
	_, a, err := Read(path)
	if err == nil && a == nil {
		err = errors.New("not an image")
	}
	if err != nil {
		return entities.Attachment{}, err
	}
	return *a, nil
}
