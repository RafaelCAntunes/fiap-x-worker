package aws

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

func NewAWSConfig(local bool) (aws.Config, error) {
	if local {
		awsEndpoint := os.Getenv("AWS_ENDPOINT")
		if awsEndpoint == "" {
			awsEndpoint = "http://localhost:4566"
		}
		log.Printf("%s", "awsendpoint definido: "+awsEndpoint)

		return config.LoadDefaultConfig(context.TODO(),
			config.WithRegion("us-east-1"),
			// Força o uso das credenciais "test" para evitar o erro de EC2 Metadata
			config.WithCredentialsProvider(credentials.StaticCredentialsProvider{
				Value: aws.Credentials{
					AccessKeyID: "test", SecretAccessKey: "test", SessionToken: "",
					Source: "Hardcoded credentials",
				},
			}),
			config.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL:           awsEndpoint,
						SigningRegion: "us-east-1",
					}, nil
				})),
		)
	}
	return config.LoadDefaultConfig(context.TODO(), config.WithRegion("us-east-1"))
}
