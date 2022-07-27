package dynamodb

import (
	"log"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/types"
)

var (
	dealsTable = os.Getenv("DEALS_TABLE")
)

// DeleteDeal removes a ProductDiscount entry from the appropriate table
func (ss *StoreSession) DeleteDeal(productID uint64) (err error) {
	d := &types.Deal{
		Key:       "deals",
		ProductID: productID,
	}
	return ss.deleteByType(d)
}

// GetDeal gets an item from the specified alternate index.
func (ss *StoreSession) GetDeal(productID uint64) (d *types.Deal, err error) {
	d = &types.Deal{
		Key:       "deals",
		ProductID: productID,
	}
	err = ss.getByType(d)
	return d, err
}

// GetAllDeals fetches the current best deals on offer
func (ss *StoreSession) GetAllDeals(startKey string, limit uint) (deals []*types.Deal, endKey string, count int64, err error) {
	var (
		expr       expression.Expression
		detailsOut *dynamodb.DescribeTableOutput
		detailsIn  = dynamodb.DescribeTableInput{}
		keyDeals   = expression.Key("key").Equal(expression.Value("deals"))
		input      = &dynamodb.QueryInput{
			TableName:        aws.String(dealsTable),
			IndexName:        aws.String("discountIndex"),
			ScanIndexForward: aws.Bool(false),
			Limit:            aws.Int64(int64(limit)),
		}
	)
	deals = []*types.Deal{}

	if expr, err = expression.NewBuilder().WithKeyCondition(keyDeals).Build(); err != nil {
		log.Print("expr err")
		return deals, endKey, count, err
	}
	input.KeyConditionExpression = expr.KeyCondition()
	input.ExpressionAttributeNames = expr.Names()
	input.ExpressionAttributeValues = expr.Values()

	if startKey != "" {
		startKeyArr := strings.Split(startKey, ":")
		input.ExclusiveStartKey = map[string]*dynamodb.AttributeValue{
			"key":       {S: aws.String("deals")},
			"discount":  {N: aws.String(startKeyArr[1])},
			"productID": {N: aws.String(startKeyArr[0])},
		}
	}

	result, err := ss.Query(input)
	if err != nil {
		log.Print("query err")
		return deals, endKey, count, err
	}

	if result.LastEvaluatedKey != nil {
		endKey = *result.LastEvaluatedKey["productID"].N + ":" + *result.LastEvaluatedKey["discount"].N
	}

	if err = dynamodbattribute.UnmarshalListOfMaps(result.Items, &deals); err != nil {
		log.Print("unmarshal err")
		return deals, endKey, count, err
	}

	detailsIn.TableName = aws.String(dealsTable)
	detailsOut, err = ss.DescribeTable(&detailsIn)
	count = *detailsOut.Table.ItemCount

	return deals, endKey, count, err
}

// PutDeal adds a ProductDiscount entry to the appropriate table
func (ss *StoreSession) PutDeal(d *types.Deal) error {
	return ss.putByType(d)
}
