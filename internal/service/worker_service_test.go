package service

import (
	"errors"
	"fiap-x-worker/internal/domain"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)


type MockVideoRepo struct {
	mock.Mock
}

func (m *MockVideoRepo) FindByID(id string) (*domain.Video, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Video), args.Error(1)
}

func (m *MockVideoRepo) Update(v *domain.Video) error {
	return m.Called(v).Error(0)
}

func (m *MockVideoRepo) Create(v *domain.Video) error {
	return m.Called(v).Error(0)
}

func (m *MockVideoRepo) FindByUserID(uid string) ([]domain.Video, error) {
	args := m.Called(uid)
	return args.Get(0).([]domain.Video), args.Error(1)
}

type MockS3 struct {
	mock.Mock
}

func (m *MockS3) DownloadVideo(key, localPath string) error {
	return m.Called(key, localPath).Error(0)
}

func (m *MockS3) UploadZip(localPath, key string) (string, error) {
	args := m.Called(localPath, key)
	return args.String(0), args.Error(1)
}

type MockSQS struct {
	mock.Mock
}

func (m *MockSQS) DeleteMessage(receiptHandle string) error {
	return m.Called(receiptHandle).Error(0)
}

type MockProcessor struct {
	mock.Mock
}

func (m *MockProcessor) ExtractFrames(inputPath, outputDir string) error {
	return m.Called(inputPath, outputDir).Error(0)
}


func TestWorkerService_ProcessMessage_Success(t *testing.T) {
	mockRepo := new(MockVideoRepo)
	mockS3 := new(MockS3)
	mockSQS := new(MockSQS)
	mockProc := new(MockProcessor)

	video := &domain.Video{ID: "123", S3InputKey: "input.mp4"}

	mockRepo.On("FindByID", "123").Return(video, nil)
	mockRepo.On("Update", mock.Anything).Return(nil)
	mockS3.On("DownloadVideo", "input.mp4", mock.Anything).Return(nil)
	mockProc.On("ExtractFrames", mock.Anything, mock.Anything).Return(nil)
	mockS3.On("UploadZip", mock.Anything, "123.zip").Return("output.zip", nil)
	mockSQS.On("DeleteMessage", "handle-abc").Return(nil)

	svc := &WorkerService{
		Repo:      mockRepo,
		S3:        mockS3,
		SQS:       mockSQS,
		Processor: mockProc,
	}

	svc.ProcessMessage("123", "handle-abc")

	assert.Equal(t, "COMPLETED", string(video.Status))
	assert.Equal(t, "output.zip", video.S3OutputKey)
	mockRepo.AssertExpectations(t)
}

func TestWorkerService_ProcessMessage_FFmpegError(t *testing.T) {
	mockRepo := new(MockVideoRepo)
	mockS3 := new(MockS3)
	mockProc := new(MockProcessor)

	video := &domain.Video{ID: "123"}
	mockRepo.On("FindByID", "123").Return(video, nil)
	mockRepo.On("Update", mock.Anything).Return(nil)
	mockS3.On("DownloadVideo", mock.Anything, mock.Anything).Return(nil)

	mockProc.On("ExtractFrames", mock.Anything, mock.Anything).Return(errors.New("ffmpeg failure"))

	svc := &WorkerService{
		Repo:      mockRepo,
		S3:        mockS3,
		Processor: mockProc,
	}

	svc.ProcessMessage("123", "handle")

	assert.Equal(t, "ERROR", string(video.Status))
}

func TestWorkerService_ProcessMessage_S3UploadError(t *testing.T) {
	mockRepo := new(MockVideoRepo)
	mockS3 := new(MockS3)
	mockProc := new(MockProcessor)

	video := &domain.Video{ID: "123"}
	mockRepo.On("FindByID", "123").Return(video, nil)
	mockRepo.On("Update", mock.Anything).Return(nil)
	mockS3.On("DownloadVideo", mock.Anything, mock.Anything).Return(nil)
	mockProc.On("ExtractFrames", mock.Anything, mock.Anything).Return(nil)

	mockS3.On("UploadZip", mock.Anything, mock.Anything).Return("", errors.New("s3 upload fail"))

	svc := &WorkerService{
		Repo:      mockRepo,
		S3:        mockS3,
		Processor: mockProc,
	}

	svc.ProcessMessage("123", "handle")

	assert.Equal(t, "ERROR", string(video.Status))
}

func TestWorkerService_CreateZip(t *testing.T) {
	svc := &WorkerService{}

	tempDir, _ := os.MkdirTemp("", "zip_test")
	defer os.RemoveAll(tempDir)

	testFile := filepath.Join(tempDir, "frame_001.png")
	os.WriteFile(testFile, []byte("fake image data"), 0644)

	zipPath := svc.CreateZip(tempDir)
	defer os.Remove(zipPath)

	assert.FileExists(t, zipPath)

	fileInfo, _ := os.Stat(zipPath)
	assert.Greater(t, fileInfo.Size(), int64(0))
}

func TestVideoProcessor_ExtractFrames_Error(t *testing.T) {
	p := &VideoProcessor{}

	err := p.ExtractFrames("video.mp4", "/:/invalid")
	assert.Error(t, err)
}
