package dynamodb

import (
	"os"

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/nikolaigeorgie/hypremium_serverless/integration-service/src/types"
)

var (
	integrationProfilesTable = os.Getenv("INTEGRATION_PROFILES_TABLE")
)

// StoreTable defines an implementation of model store interfaces
type StoreTable struct {
	session   *dynamodb.DynamoDB
	tableName string
}

// NewIntegrationProfilesTableSession opens a new session with DynamoDB
func NewIntegrationProfilesTableSession() *StoreTable {
	return &StoreTable{
		session:   dynamodb.New(session.Must(session.NewSession())),
		tableName: integrationProfilesTable,
	}
}

func (st *StoreTable) deleteByType(i interface{}) (err error) {
	var (
		key map[string]*dynamodb.AttributeValue
	)

	switch t := i.(type) {
	case *types.IntegrationProfile:
		if key, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}
	}

	_, err = st.session.DeleteItem(&dynamodb.DeleteItemInput{
		Key:       key,
		TableName: &st.tableName,
	})

	return err
}

func (st *StoreTable) putByType(i interface{}) (err error) {
	var (
		item map[string]*dynamodb.AttributeValue
	)

	switch t := i.(type) {
	case *types.IntegrationProfile:
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}
	}

	_, err = st.session.PutItem(&dynamodb.PutItemInput{
		Item:      item,
		TableName: &st.tableName,
	})

	return err
}

func (st *StoreTable) getByType(i interface{}) (err error) {
	var (
		out  *dynamodb.GetItemOutput
		item map[string]*dynamodb.AttributeValue
	)

	switch t := i.(type) {
	case *types.IntegrationProfile:
		if item, err = dynamodbattribute.MarshalMap(t); err != nil {
			return err
		}
	}

	if out, err = st.session.GetItem(&dynamodb.GetItemInput{
		Key:       item,
		TableName: &st.tableName,
	}); err != nil {
		return err
	}

	switch t := i.(type) {
	case *types.IntegrationProfile:
		err = dynamodbattribute.UnmarshalMap(out.Item, t)
	}

	return err
}
