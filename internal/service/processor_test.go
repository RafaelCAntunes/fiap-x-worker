package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProcessVideo_Logic(t *testing.T) {
	svc := &WorkerService{}

	tempDir, err := os.MkdirTemp("", "worker_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	t.Run("Sucesso: Deve criar o ZIP após extrair frames", func(t *testing.T) {
		framePath := filepath.Join(tempDir, "frame_001.jpg")
		err := os.WriteFile(framePath, []byte("imagem fake"), 0644)
		assert.NoError(t, err)

		zipPath := svc.CreateZip(tempDir)
		defer os.Remove(zipPath)

		assert.FileExists(t, zipPath)

		info, err := os.Stat(zipPath)
		assert.NoError(t, err)
		assert.Greater(t, info.Size(), int64(0))
	})

	t.Run("Tentativa de extração em diretório inválido", func(t *testing.T) {
		p := &VideoProcessor{}

		err := p.ExtractFrames("video.mp4", "Z:/caminho/impossivel/proibido")

		assert.Error(t, err)
	})
}
