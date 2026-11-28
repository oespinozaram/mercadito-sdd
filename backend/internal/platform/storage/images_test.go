package storage

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// jpegWithGPS arma un JPEG válido y le inserta un segmento APP1/Exif con una marca de GPS.
func jpegWithGPS(t *testing.T) []byte {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2000, 1000))
	for x := 0; x < 2000; x++ {
		for y := 0; y < 1000; y++ {
			img.Set(x, y, color.RGBA{200, 30, 30, 255})
		}
	}
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	payload := append([]byte("Exif\x00\x00"), []byte("GPSLatitude=21.5 GPSLongitude=-104.9")...)
	seg := append([]byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}, payload...)
	b := buf.Bytes()
	return append(append(append([]byte{}, b[:2]...), seg...), b[2:]...)
}

func TestSaveStripsExifAndResizes(t *testing.T) {
	s, err := New(t.TempDir())
	require.NoError(t, err)
	src := jpegWithGPS(t)
	require.Contains(t, string(src), "GPSLatitude")

	name, thumb, err := s.Save(bytes.NewReader(src))
	require.NoError(t, err)

	out, err := os.ReadFile(filepath.Join(s.Dir, name))
	require.NoError(t, err)
	assert.NotContains(t, string(out), "GPSLatitude")
	assert.NotContains(t, string(out), "Exif")
	cfg, _, err := image.DecodeConfig(bytes.NewReader(out))
	require.NoError(t, err)
	assert.Equal(t, 1600, cfg.Width)

	tb, err := os.ReadFile(filepath.Join(s.Dir, thumb))
	require.NoError(t, err)
	tcfg, _, _ := image.DecodeConfig(bytes.NewReader(tb))
	assert.Equal(t, 400, tcfg.Width)
}

func TestSaveRejectsNonImagesAndHugeFiles(t *testing.T) {
	s, _ := New(t.TempDir())
	_, _, err := s.Save(bytes.NewReader([]byte("<html>no soy una imagen</html>")))
	assert.ErrorIs(t, err, ErrInvalidImage)
	_, _, err = s.Save(bytes.NewReader(make([]byte, MaxBytes+10)))
	assert.ErrorIs(t, err, ErrTooLarge)
}
