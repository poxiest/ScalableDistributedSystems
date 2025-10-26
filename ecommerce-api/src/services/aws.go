package services

import (
	"log"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sns"
	"github.com/aws/aws-sdk-go/service/sqs"
)

type AWSService struct {
	SNSClient *sns.SNS
	SQSClient *sqs.SQS
	TopicArn  string
	QueueURL  string
}

func NewAWSService(topicArn, queueURL string) *AWSService {
	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String("us-east-1"),
	}))

	return &AWSService{
		SNSClient: sns.New(sess),
		SQSClient: sqs.New(sess),
		TopicArn:  topicArn,
		QueueURL:  queueURL,
	}
}

func (a *AWSService) PublishOrderEvent(message string) error {
	input := &sns.PublishInput{
		Message:  aws.String(message),
		TopicArn: aws.String(a.TopicArn),
	}

	result, err := a.SNSClient.Publish(input)
	if err != nil {
		log.Printf("[SNS] Failed to publish message: %v", err)
		return err
	}

	log.Printf("[SNS] Message published successfully. MessageId: %s", *result.MessageId)
	return nil
}

func (a *AWSService) ReceiveMessages(maxMessages int64) ([]*sqs.Message, error) {
	input := &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(a.QueueURL),
		MaxNumberOfMessages: aws.Int64(maxMessages),
		WaitTimeSeconds:     aws.Int64(20),
		VisibilityTimeout:   aws.Int64(30),
	}

	result, err := a.SQSClient.ReceiveMessage(input)
	if err != nil {
		log.Printf("[SQS] Failed to receive messages: %v", err)
		return nil, err
	}

	return result.Messages, nil
}

func (a *AWSService) DeleteMessage(receiptHandle string) error {
	input := &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(a.QueueURL),
		ReceiptHandle: aws.String(receiptHandle),
	}

	_, err := a.SQSClient.DeleteMessage(input)
	if err != nil {
		log.Printf("[SQS] Failed to delete message: %v", err)
		return err
	}

	return nil
}
