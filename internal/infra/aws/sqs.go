package aws

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type SQSAdapter struct {
	Client   *sqs.Client
	QueueURL string
}

type VideoMessage struct {
	VideoID string `json:"video_id"`
}

func NewSQSAdapter(cfg aws.Config, queueURL string) *SQSAdapter {
	return &SQSAdapter{
		Client:   sqs.NewFromConfig(cfg),
		QueueURL: queueURL,
	}
}

func (s *SQSAdapter) ReceiveMessage() (*VideoMessage, string, error) {
	output, err := s.Client.ReceiveMessage(context.TODO(), &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(s.QueueURL),
		MaxNumberOfMessages: 1,
		WaitTimeSeconds:     20,
		VisibilityTimeout:   300, // tempo que a msg fica invisivel pros outros workers
	})

	if err != nil || len(output.Messages) == 0 {
		return nil, "", err
	}

	msg := output.Messages[0]
	var videoMsg VideoMessage
	if err := json.Unmarshal([]byte(*msg.Body), &videoMsg); err != nil {
		return nil, "", err
	}

	return &videoMsg, *msg.ReceiptHandle, nil
}

func (s *SQSAdapter) DeleteMessage(receiptHandle string) error {
	_, err := s.Client.DeleteMessage(context.TODO(), &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(s.QueueURL),
		ReceiptHandle: aws.String(receiptHandle),
	})
	return err
}
