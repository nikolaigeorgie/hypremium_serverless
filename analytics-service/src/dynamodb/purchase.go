package dynamodb

import (
	"log"
	"os"
	"strconv"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/aws/aws-sdk-go/service/dynamodb/expression"
	"github.com/nikolaigeorgie/hypremium_serverless/analytics-service/src/types"
)

var (
	purchasesTable      = os.Getenv("PURCHASES_TABLE")
	hourlyAveragesTable = os.Getenv("HOURLY_AVERAGES_TABLE")
	dailyAveragesTable  = os.Getenv("DAILY_AVERAGES_TABLE")
	weeklyAveragesTable = os.Getenv("WEEKLY_AVERAGES_TABLE")
)

// DeleteHourlyAverage removes an HourlyAverage entry from the appropriate table
func (ss *StoreSession) DeleteHourlyAverage(productID uint64, hour uint64) error {
	a := &types.HourlyAverage{
		ProductID: productID,
		Hour:      hour,
	}

	return ss.deleteByType(a)
}

// DeleteDailyAverage removes a DailyAverage entry from the appropriate table
func (ss *StoreSession) DeleteDailyAverage(productID uint64, day uint64) error {
	a := &types.DailyAverage{
		ProductID: productID,
		Day:       day,
	}

	return ss.deleteByType(a)
}

// DeleteWeeklyAverage removes a WeeklyAverage entry from the appropriate table
func (ss *StoreSession) DeleteWeeklyAverage(productID uint64, week uint64) error {
	a := &types.WeeklyAverage{
		ProductID: productID,
		Week:      week,
	}

	return ss.deleteByType(a)
}

// GetAllHourlyAverages gets all HourlyAverages from the appropriate table
func (ss *StoreSession) GetAllHourlyAverages() (as []types.HourlyAverage, err error) {
	as = []types.HourlyAverage{}

	err = ss.getAllByType(&as)
	return as, err
}

// GetAllDailyAverages gets all DailyAverages from the appropriate table
func (ss *StoreSession) GetAllDailyAverages() (as []types.DailyAverage, err error) {
	as = []types.DailyAverage{}

	err = ss.getAllByType(&as)
	return as, err
}

// GetAllWeeklyAverages gets all WeeklyAverages from the appropriate table
func (ss *StoreSession) GetAllWeeklyAverages() (as []types.WeeklyAverage, err error) {
	as = []types.WeeklyAverage{}

	err = ss.getAllByType(&as)
	return as, err
}

// GetHourlyAverage removes an HourlyAverage entry from the appropriate table
func (ss *StoreSession) GetHourlyAverage(productID uint64, hour uint64) (a *types.HourlyAverage, err error) {
	a = &types.HourlyAverage{
		ProductID: productID,
		Hour:      hour,
	}

	err = ss.getByType(a)
	return a, err
}

// GetDailyAverage removes a DailyAverage entry from the appropriate table
func (ss *StoreSession) GetDailyAverage(productID uint64, day uint64) (a *types.DailyAverage, err error) {
	a = &types.DailyAverage{
		ProductID: productID,
		Day:       day,
	}

	err = ss.getByType(a)
	return a, err
}

// GetWeeklyAverage removes a WeeklyAverage entry from the appropriate table
func (ss *StoreSession) GetWeeklyAverage(productID uint64, week uint64) (a *types.WeeklyAverage, err error) {
	a = &types.WeeklyAverage{
		ProductID: productID,
		Week:      week,
	}

	err = ss.getByType(a)
	return a, err
}

// PutDailyAverage updates the current day's price Average
func (ss *StoreSession) PutDailyAverage(avg *types.DailyAverage) error {
	return ss.putByType(avg)
}

// PutHourlyAverage updates the current hour's price Average
func (ss *StoreSession) PutHourlyAverage(avg *types.HourlyAverage) error {
	return ss.putByType(avg)
}

// PutPurchase is the put method for a Purchase
func (ss *StoreSession) PutPurchase(p *types.Purchase) error {
	return ss.putByType(p)
}

// PutWeeklyAverage updates the current week's price Average
func (ss *StoreSession) PutWeeklyAverage(avg *types.WeeklyAverage) error {
	return ss.putByType(avg)
}

// GetHourlyAverages fetches the relevant price graph data from the Purchases table
func (ss *StoreSession) GetHourlyAverages(productID uint64) ([]*types.HourlyAverage, error) {
	var (
		queryExpr expression.Expression
		queryOut  *dynamodb.QueryOutput
		err       error

		keyProductID  = expression.Key("productID").Equal(expression.Value(productID))
		keyTime       = expression.Key("hour").Between(expression.Value(0), expression.Value(23))
		keyConditions = expression.KeyAnd(keyProductID, keyTime)
		out           = []*types.HourlyAverage{}
	)

	queryExpr, err = expression.NewBuilder().WithKeyCondition(keyConditions).Build()
	if err != nil {
		return nil, err
	}

	input := &dynamodb.QueryInput{
		KeyConditionExpression:    queryExpr.KeyCondition(),
		ExpressionAttributeValues: queryExpr.Values(),
		ExpressionAttributeNames:  queryExpr.Names(),
		ProjectionExpression:      queryExpr.Projection(),
		TableName:                 aws.String(hourlyAveragesTable),
	}

	queryOut, err = ss.Query(input)
	if err != nil {
		return nil, err
	}

	err = dynamodbattribute.UnmarshalListOfMaps(queryOut.Items, &out)

	return out, err
}

// GetDailyAverages fetches the relevant price graph data from the Purchases table
func (ss *StoreSession) GetDailyAverages(productID uint64, limit uint64) ([]*types.DailyAverage, error) {
	var (
		queryExpr expression.Expression
		queryOut  *dynamodb.QueryOutput
		err       error

		keyProductID  = expression.Key("productID").Equal(expression.Value(productID))
		keyTime       = expression.Key("day").Between(expression.Value(0), expression.Value(limit))
		keyConditions = expression.KeyAnd(keyProductID, keyTime)
		out           = []*types.DailyAverage{}
	)

	queryExpr, err = expression.NewBuilder().WithKeyCondition(keyConditions).Build()
	if err != nil {
		return nil, err
	}

	input := &dynamodb.QueryInput{
		KeyConditionExpression:    queryExpr.KeyCondition(),
		ExpressionAttributeValues: queryExpr.Values(),
		ExpressionAttributeNames:  queryExpr.Names(),
		ProjectionExpression:      queryExpr.Projection(),
		TableName:                 aws.String(dailyAveragesTable),
	}

	queryOut, err = ss.Query(input)
	if err != nil {
		return nil, err
	}

	err = dynamodbattribute.UnmarshalListOfMaps(queryOut.Items, &out)

	return out, err
}

// GetWeeklyAverages fetches the relevant price graph data from the Purchases table
func (ss *StoreSession) GetWeeklyAverages(productID uint64, limit uint64) ([]*types.WeeklyAverage, error) {
	var (
		queryExpr expression.Expression
		queryOut  *dynamodb.QueryOutput
		err       error

		keyProductID  = expression.Key("productID").Equal(expression.Value(productID))
		keyTime       = expression.Key("week").Between(expression.Value(0), expression.Value(limit))
		keyConditions = expression.KeyAnd(keyProductID, keyTime)
		out           = []*types.WeeklyAverage{}
	)

	queryExpr, err = expression.NewBuilder().WithKeyCondition(keyConditions).Build()
	if err != nil {
		return nil, err
	}

	input := &dynamodb.QueryInput{
		KeyConditionExpression:    queryExpr.KeyCondition(),
		ExpressionAttributeValues: queryExpr.Values(),
		ExpressionAttributeNames:  queryExpr.Names(),
		ProjectionExpression:      queryExpr.Projection(),
		TableName:                 aws.String(weeklyAveragesTable),
	}

	queryOut, err = ss.Query(input)
	if err != nil {
		return nil, err
	}

	err = dynamodbattribute.UnmarshalListOfMaps(queryOut.Items, &out)

	return out, err
}

// GetUniqueProductIDs fetches unique Product IDs off the Purchases table
func (ss *StoreSession) GetUniqueProductIDs() ([]uint64, error) {
	var (
		queryExpr expression.Expression
		scanOut   *dynamodb.ScanOutput
		err       error

		out  = []uint64{}
		proj = expression.NamesList(expression.Name("productID"))
	)

	queryExpr, err = expression.NewBuilder().WithProjection(proj).Build()
	if err != nil {
		return nil, err
	}

	input := &dynamodb.ScanInput{
		ExpressionAttributeNames:  queryExpr.Names(),
		ExpressionAttributeValues: queryExpr.Values(),
		FilterExpression:          queryExpr.Filter(),
		ProjectionExpression:      queryExpr.Projection(),
		TableName:                 aws.String(purchasesTable),
	}

	scanOut, err = ss.Scan(input)
	if err != nil {
		return nil, err
	}

	for _, v := range scanOut.Items {
		id, err := strconv.ParseUint(*v["productID"].N, 10, 32)
		if err != nil {
			return nil, err
		}

		out = append(out, id)
	}

	return unique(out), nil
}

// PutAverages is the put method for the Averages objects
func (ss *StoreSession) PutAverages(avgs interface{}) error {
	var (
		ri         dynamodb.WriteRequest
		writeArray []*dynamodb.WriteRequest
		err        error

		input = dynamodb.BatchWriteItemInput{}
	)

	switch avgsArr := avgs.(type) {
	case []*types.HourlyAverage:
		if len(avgsArr) == 0 {
			return err
		}
		for _, v := range avgsArr {
			ri, err = ss.batchItem(v)
			if err != nil {
				log.Printf("error in batchItem: %v", err)
			}

			writeArray = append(writeArray, &ri)
		}

		input.RequestItems = map[string][]*dynamodb.WriteRequest{
			hourlyAveragesTable: writeArray,
		}

	case []*types.DailyAverage:
		if len(avgsArr) == 0 {
			return err
		}
		for _, v := range avgsArr {
			ri, err = ss.batchItem(v)
			if err != nil {
				log.Printf("error in batchItem: %v", err)
			}

			writeArray = append(writeArray, &ri)
		}

		input.RequestItems = map[string][]*dynamodb.WriteRequest{
			dailyAveragesTable: writeArray,
		}

	case []*types.WeeklyAverage:
		if len(avgsArr) == 0 {
			return err
		}
		for _, v := range avgsArr {
			ri, err = ss.batchItem(v)
			if err != nil {
				log.Printf("error in batchItem: %v", err)
			}

			writeArray = append(writeArray, &ri)
		}

		input.RequestItems = map[string][]*dynamodb.WriteRequest{
			weeklyAveragesTable: writeArray,
		}
	}

	_, err = ss.BatchWriteItem(&input)

	return err
}

// QueryPurchases will fetch Purchase entries by their Product's ID within the given time constraints
func (ss *StoreSession) QueryPurchases(productID uint64, startDate uint64, endDate uint64) ([]*types.Purchase, error) {
	var (
		queryExpr expression.Expression
		queryOut  *dynamodb.QueryOutput
		err       error

		keyProductID  = expression.Key("productID").Equal(expression.Value(productID))
		keyTime       = expression.Key("time").Between(expression.Value(startDate), expression.Value(endDate))
		keyConditions = expression.KeyAnd(keyProductID, keyTime)
	)

	queryExpr, err = expression.NewBuilder().WithKeyCondition(keyConditions).Build()
	if err != nil {
		return nil, err
	}

	input := &dynamodb.QueryInput{
		KeyConditionExpression:    queryExpr.KeyCondition(),
		ExpressionAttributeValues: queryExpr.Values(),
		ExpressionAttributeNames:  queryExpr.Names(),
		ProjectionExpression:      queryExpr.Projection(),
		TableName:                 aws.String(purchasesTable),
	}

	queryOut, err = ss.Query(input)
	if err != nil {
		return nil, err
	}

	var out []*types.Purchase
	qi := queryOut.Items
	for _, v := range qi {
		p := &types.Purchase{}
		err = dynamodbattribute.UnmarshalMap(v, p)
		if err != nil {
			return nil, err
		}

		out = append(out, p)
	}

	return out, err
}

func (ss *StoreSession) batchItem(i interface{}) (dynamodb.WriteRequest, error) {
	var (
		as  map[string]*dynamodb.AttributeValue
		err error

		ri = dynamodb.WriteRequest{}
	)

	as, err = dynamodbattribute.MarshalMap(i)
	if err != nil {
		return ri, err
	}

	ri.PutRequest = &dynamodb.PutRequest{
		Item: as,
	}

	return ri, err
}

// credit: http://www.golangprograms.com/remove-duplicate-values-from-slice.html
func unique(in []uint64) []uint64 {
	keys := make(map[uint64]bool)
	list := []uint64{}
	for _, entry := range in {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}
