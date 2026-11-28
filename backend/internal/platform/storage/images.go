// Package storage guarda fotos en disco: valida el tipo real, redimensiona y re-codifica a JPEG,
// lo que elimina EXIF y GPS (research.md §9, Principio V).
package storage

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	_ "golang.org/x/image/webp" // registra el decodificador WebP
)

const MaxBytes = 5 << 20

var (
	ErrTooLarge     = errors.New("imagen demasiado grande")
	ErrInvalidImage = errors.New("archivo de imagen no válido")
)

type Store struct{ Dir string }

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{Dir: dir}, nil
}

// Save devuelve los nombres de archivo (no rutas) de la imagen grande y de la miniatura.
func (s *Store) Save(r io.Reader) (name, thumb string, err error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return "", "", err
	}
	if len(raw) > MaxBytes {
		return "", "", ErrTooLarge
	}
	switch http.DetectContentType(raw) {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return "", "", ErrInvalidImage
	}
	img, err := imaging.Decode(bytes.NewReader(raw), imaging.AutoOrientation(true))
	if err != nil {
		return "", "", ErrInvalidImage
	}
	id := uuid.NewString()
	name, thumb = id+".jpg", id+"_thumb.jpg"
	if err := s.write(name, fit(img, 1600)); err != nil {
		return "", "", err
	}
	if err := s.write(thumb, fit(img, 400)); err != nil {
		os.Remove(filepath.Join(s.Dir, name))
		return "", "", err
	}
	return name, thumb, nil
}

func fit(img image.Image, max int) image.Image {
	b := img.Bounds()
	if b.Dx() > max || b.Dy() > max {
		img = imaging.Fit(img, max, max, imaging.Lanczos)
	}
	// Aplana transparencias sobre blanco para que el JPEG no quede negro.
	bg := imaging.New(img.Bounds().Dx(), img.Bounds().Dy(), color.White)
	return imaging.OverlayCenter(bg, img, 1)
}

func (s *Store) write(name string, img image.Image) error {
	f, err := os.Create(filepath.Join(s.Dir, name))
	if err != nil {
		return err
	}
	defer f.Close()
	return imaging.Encode(f, img, imaging.JPEG, imaging.JPEGQuality(82))
}

// Delete borra archivos ignorando los que no existan o vengan vacíos.
func (s *Store) Delete(names ...string) {
	for _, n := range names {
		if n == "" || n != filepath.Base(n) {
			continue
		}
		os.Remove(filepath.Join(s.Dir, n))
	}
}

// URL convierte un nombre guardado en la ruta pública.
func URL(name string) string {
	if name == "" {
		return ""
	}
	return "/uploads/" + name
}
