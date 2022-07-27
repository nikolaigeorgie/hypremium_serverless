package main

import (
	"errors"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema/user"
)

func handler(ce events.CognitoEventUserPoolsPostConfirmation) (events.CognitoEventUserPoolsPostConfirmation, error) {
	var (
		u user.User

		db = schema.ConnectDB()
	)

	defer db.Close()

	cui := user.CreateOrUpdateInput{
		DB:       db,
		ID:       ce.UserName,
		Email:    ce.Request.UserAttributes["email"],
		Phone:    ce.Request.UserAttributes["phone_number"],
		Username: ce.Request.UserAttributes["preferred_username"],
		FullName: ce.Request.UserAttributes["name"],
	}

	switch {
	case strings.HasPrefix(ce.TriggerSource, "PostAuthentication"):
		err := u.CreateOrUpdate(cui)
		if err != nil {
			return events.CognitoEventUserPoolsPostConfirmation{}, err
		}

		return ce, nil
	case strings.HasPrefix(ce.TriggerSource, "PostConfirmation"):
		err := u.CreateOrUpdate(cui)
		if err != nil {
			return events.CognitoEventUserPoolsPostConfirmation{}, err
		}

		return ce, nil
	}

	return events.CognitoEventUserPoolsPostConfirmation{}, errors.New("unsupported cognito trigger")
}

func main() {
	lambda.Start(handler)
}
