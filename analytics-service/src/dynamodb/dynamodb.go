package dynamodb

import (
	"fmt"

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/types"
)

// StoreSession defines an implementation of model store interfaces
type StoreSession struct {
	*dynamodb.DynamoDB
}

// NewStoreSession opens a new session with DynamoDB
func NewStoreSession() *StoreSession {
	return &StoreSession{DynamoDB: dynamodb.New(session.Must(session.NewSession()))}
}

func (ss *StoreSession) deleteByType(i interface{}) (err error) {
	var (
		tbl *string
		key map[string]*dynamodb.AttributeValue
	)

	switch t := i.(type) {
	case *types.Deal:
		tbl = &dealsTable
		if key, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.Purchase:
		tbl = &purchasesTable
		if key, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.HourlyAverage:
		tbl = &hourlyAveragesTable
		if key, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}
		fmt.Printf("key: %#v", key)

	case *types.DailyAverage:
		tbl = &dailyAveragesTable
		if key, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.WeeklyAverage:
		tbl = &weeklyAveragesTable
		if key, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}
	}

	_, err = ss.DeleteItem(&dynamodb.DeleteItemInput{
		Key:       key,
		TableName: tbl,
	})

	return err
}

func (ss *StoreSession) putByType(i interface{}) (err error) {
	var (
		tbl  *string
		item map[string]*dynamodb.AttributeValue
	)

	switch t := i.(type) {
	case *types.Deal:
		tbl = &dealsTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.Purchase:
		tbl = &purchasesTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.HourlyAverage:
		tbl = &hourlyAveragesTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.DailyAverage:
		tbl = &dailyAveragesTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.WeeklyAverage:
		tbl = &weeklyAveragesTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}
	}

	_, err = ss.PutItem(&dynamodb.PutItemInput{
		Item:      item,
		TableName: tbl,
	})

	return err
}

func (ss *StoreSession) getAllByType(i interface{}) (err error) {
	var (
		out *dynamodb.ScanOutput
		tbl *string
	)

	switch i.(type) {
	case *[]types.Deal:
		tbl = &dealsTable

	case *[]types.Purchase:
		tbl = &purchasesTable

	case *[]types.HourlyAverage:
		tbl = &hourlyAveragesTable

	case *[]types.DailyAverage:
		tbl = &dailyAveragesTable

	case *[]types.WeeklyAverage:
		tbl = &weeklyAveragesTable
	}

	if out, err = ss.Scan(&dynamodb.ScanInput{
		TableName: tbl,
	}); err != nil {
		return err
	}

	switch t := i.(type) {
	case *[]types.Deal:
		err = dynamodbattribute.UnmarshalListOfMaps(out.Items, t)

	case *[]types.Purchase:
		err = dynamodbattribute.UnmarshalListOfMaps(out.Items, t)

	case *[]types.HourlyAverage:
		err = dynamodbattribute.UnmarshalListOfMaps(out.Items, t)

	case *[]types.DailyAverage:
		err = dynamodbattribute.UnmarshalListOfMaps(out.Items, t)

	case *[]types.WeeklyAverage:
		err = dynamodbattribute.UnmarshalListOfMaps(out.Items, t)
	}

	return err
}

func (ss *StoreSession) getByType(i interface{}) (err error) {
	var (
		out  *dynamodb.GetItemOutput
		tbl  *string
		item map[string]*dynamodb.AttributeValue
	)

	switch t := i.(type) {
	case *types.Deal:
		tbl = &dealsTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.Purchase:
		tbl = &purchasesTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.HourlyAverage:
		tbl = &hourlyAveragesTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.DailyAverage:
		tbl = &dailyAveragesTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}

	case *types.WeeklyAverage:
		tbl = &weeklyAveragesTable
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}
	}

	if out, err = ss.GetItem(&dynamodb.GetItemInput{
		Key:       item,
		TableName: tbl,
	}); err != nil {
		return err
	}

	switch t := i.(type) {
	case *types.Deal:
		err = dynamodbattribute.UnmarshalMap(out.Item, t)

	case *types.Purchase:
		err = dynamodbattribute.UnmarshalMap(out.Item, t)

	case *types.HourlyAverage:
		err = dynamodbattribute.UnmarshalMap(out.Item, t)

	case *types.DailyAverage:
		err = dynamodbattribute.UnmarshalMap(out.Item, t)

	case *types.WeeklyAverage:
		err = dynamodbattribute.UnmarshalMap(out.Item, t)
	}

	return err
}
