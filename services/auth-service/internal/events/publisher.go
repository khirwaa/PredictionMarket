package events

import (
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sqs"
)

type Publisher struct {
	client   *sqs.SQS
	queueURL string
}

func NewPublisher(queueURL, region string) *Publisher {
	sess := session.Must(session.NewSession(&aws.Config{
		Region: aws.String(region),
	}))
	return &Publisher{
		client:   sqs.New(sess),
		queueURL: queueURL,
	}
}

type UserCreatedMessage struct {
	Event  string `json:"event"`
	UserID string `json:"userId"`
}

// PublishUserCreated sends a user.created event to SQS so the Balance
// Service can seed the new user's starting points.
func (p *Publisher) PublishUserCreated(userID string) error {
	msg := UserCreatedMessage{
		Event:  "user.created",
		UserID: userID,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	_, err = p.client.SendMessage(&sqs.SendMessageInput{
		QueueUrl:    aws.String(p.queueURL),
		MessageBody: aws.String(string(body)),
	})
	return err
}
