package service

import (
	"archive/zip"
	"fiap-x-worker/internal/domain"
	"io"
	"log"
	"os"
	"path/filepath"
)

type S3Interface interface {
	DownloadVideo(key, localPath string) error
	UploadZip(localPath, key string) (string, error)
}

type SQSInterface interface {
	DeleteMessage(receiptHandle string) error
}

type WorkerService struct {
	Repo      domain.VideoRepository
	S3        S3Interface
	SQS       SQSInterface
	Processor VideoProcessorInterface
}

func (s *WorkerService) ProcessMessage(videoID string, receiptHandle string) {
	video, err := s.Repo.FindByID(videoID)
	if err != nil {
		log.Printf("Erro ao localizar vídeo: %v", err)
		return
	}

	video.Status = "PROCESSING"
	s.Repo.Update(video)

	localInput := filepath.Join(os.TempDir(), video.ID+".mp4")
	outputDir := filepath.Join(os.TempDir(), "frames_"+video.ID)
	defer os.Remove(localInput)
	defer os.RemoveAll(outputDir)

	if err := s.S3.DownloadVideo(video.S3InputKey, localInput); err != nil {
		s.handleError(video, "Erro download S3")
		return
	}

	if err := s.Processor.ExtractFrames(localInput, outputDir); err != nil {
		s.handleError(video, "Erro FFmpeg")
		return
	}

	zipPath := s.CreateZip(outputDir)
	defer os.Remove(zipPath)

	s3Key, err := s.S3.UploadZip(zipPath, video.ID+".zip")
	if err != nil {
		s.handleError(video, "Erro upload ZIP")
		return
	}

	video.S3OutputKey = s3Key
	video.Status = "COMPLETED"
	s.Repo.Update(video)
	s.SQS.DeleteMessage(receiptHandle)
}

func (s *WorkerService) handleError(video *domain.Video, msg string) {
	log.Printf(" %s: %s", msg, video.ID)
	video.Status = "ERROR"
	s.Repo.Update(video)
}

func (s *WorkerService) CreateZip(sourceDir string) string {
	zipFileName := sourceDir + ".zip"
	zipFile, _ := os.Create(zipFileName)
	defer zipFile.Close()

	archive := zip.NewWriter(zipFile)
	defer archive.Close()

	filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		header, _ := zip.FileInfoHeader(info)
		header.Name, _ = filepath.Rel(sourceDir, path)
		header.Method = zip.Deflate
		writer, _ := archive.CreateHeader(header)
		file, _ := os.Open(path)
		defer file.Close()
		io.Copy(writer, file)
		return nil
	})
	return zipFileName
}
