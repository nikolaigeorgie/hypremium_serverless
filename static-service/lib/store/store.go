package store

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

// FetchS3 fetches an object from S3
func FetchS3(keyString string) (*s3.GetObjectOutput, error) {
	svcS3 := s3.New(session.Must(session.NewSession()))
	input := &s3.GetObjectInput{
		Bucket: aws.String("hypremium-static"),
		Key:    aws.String(keyString),
	}

	return svcS3.GetObject(input)
}
