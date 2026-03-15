package main

import (
	"fiap-x-worker/internal/config"
	"fiap-x-worker/internal/infra/aws"
	"fiap-x-worker/internal/infra/repository"
	"fiap-x-worker/internal/service"
	"log"
	"time"
)

func main() {
	cfg := config.LoadConfig()

	isLocal := cfg.EnvVariable == "local" || cfg.EnvVariable == ""

	awsCfg, err := aws.NewAWSConfig(isLocal)
	if err != nil {
		log.Fatal("Erro ao configurar AWS:", err)
	}

	pgConfig := repository.PostgresConfig{
		Host:     cfg.DBHost,
		Port:     "5432",
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  "require",
	}

	db := repository.NewPostgresConnection(pgConfig)
	videoRepo := repository.NewPostgresVideoRepository(db)

	s3Adapter := aws.NewS3Adapter(awsCfg, cfg.S3Bucket)
	sqsAdapter := aws.NewSQSAdapter(awsCfg, cfg.SQSURL)

	processor := &service.VideoProcessor{}

	log.Println(" Worker iniciado. Aguardando mensagens do SQS...")

	workerSvc := &service.WorkerService{
		Repo:      videoRepo,
		S3:        s3Adapter,
		SQS:       sqsAdapter,
		Processor: processor,
	}

	for {
		msg, receiptHandle, err := sqsAdapter.ReceiveMessage()
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		if msg != nil {
			workerSvc.ProcessMessage(msg.VideoID, receiptHandle)
		}
	}
}
