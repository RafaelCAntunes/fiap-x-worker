package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type VideoProcessorInterface interface {
	ExtractFrames(inputPath, outputDir string) error
}

type VideoProcessor struct{}

func (p *VideoProcessor) ExtractFrames(inputPath, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}

	cmd := exec.Command("ffmpeg",
		"-i", inputPath,
		"-vf", "fps=1",
		"-y",
		filepath.Join(outputDir, "frame_%04d.png"),
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("erro no ffmpeg: %v, output: %s", err, string(output))
	}

	return nil
}
