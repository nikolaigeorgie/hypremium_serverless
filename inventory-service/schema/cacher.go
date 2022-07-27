package schema

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sqs"
	"github.com/mediocregopher/radix.v2/redis"
	"github.com/mediocregopher/radix.v2/util"
)

var (
	cacheHost   = os.Getenv("CACHE_HOST")
	roCacheHost = os.Getenv("READ_ONLY_CACHE_HOST")
)

const (
	// NilResponse is the error message when retrieving a nil response from the cache
	NilResponse   = "response is nil"
	countScore    = "-1"
	emptyPipeline = "pipeline queue empty"
	pinf          = "+inf"
	zero          = "0"
)

// ElastiCache is a struct used to house an ElasiCache Redis client.
type ElastiCache struct {
	client *redis.Client
}

// Close closes the connection to of an ElastiCache instance.
func (ec *ElastiCache) Close() {
	if err := ec.client.Close(); err != nil {
		panic("redis.Close: " + err.Error())
	}
}

// Flush is used to flush the cache and all replicas of all keys. USE WITH CAUTION.
func (ec *ElastiCache) Flush() error {
	return ec.client.Cmd("FLUSHALL").Err
}

// NewElastiCache initializes and creates an ElasiCache instance.
func NewElastiCache(readOnly bool) *ElastiCache {
	var (
		err error
		c   *redis.Client
	)

	if readOnly {
		c, err = redis.Dial("tcp", roCacheHost)
	} else {
		c, err = redis.Dial("tcp", cacheHost)
	}
	if err != nil {
		panic("redis.Dial: " + err.Error())
	}

	return &ElastiCache{client: c}
}

// NOTE: Helper Functions

// EventWroteRecently ckecks if the event input parameter specified wrote to the
// cache recently (2 seconds or less)
func (ec *ElastiCache) EventWroteRecently(event string) bool {
	const eventPrefix = "cacheEvent:"
	var res int
	var err error

	if res, err = ec.client.Cmd("PTTL", eventPrefix+event).Int(); err != nil {
		log.Printf("ElastiCache.EventWroteRecently:1 error: %v\n", err.Error())
	}

	if res > -1 {
		return true
	}

	if err = ec.client.Cmd("SET", eventPrefix+event, event, "PX", 1000).Err; err != nil {
		log.Printf("ElastiCache.EventWroteRecently:2 error: %v\n", err.Error())
	}

	return false
}

// QueueCacheReadThrough sends a readthrough request to the given AWS:SQS Queuee
func QueueCacheReadThrough(message string, payload []byte, ignoreRecentCheck bool) error {
	var (
		qURL       *sqs.GetQueueUrlOutput
		err        error
		payloadMAV sqs.MessageAttributeValue
		ignoreMAV  sqs.MessageAttributeValue
		ma         = map[string]*sqs.MessageAttributeValue{}
		sess       = session.Must(session.NewSession(&aws.Config{Region: aws.String("us-west-2")}))
		svc        = sqs.New(sess)
	)
	ignoreMAV.SetDataType("String").SetStringValue(strconv.FormatBool(ignoreRecentCheck))
	ma["ignoreRecentCheck"] = &ignoreMAV

	if qURL, err = svc.GetQueueUrl(&sqs.GetQueueUrlInput{
		QueueName: aws.String(os.Getenv("READTHROUGH_QUEUE")),
	}); err != nil {
		return err
	}

	if payload != nil {
		payloadMAV.SetDataType("Binary").SetBinaryValue(payload)
		ma["payload"] = &payloadMAV
	}

	smi := &sqs.SendMessageInput{
		MessageBody:       aws.String(message),
		QueueUrl:          qURL.QueueUrl,
		MessageAttributes: ma,
	}

	_, err = svc.SendMessage(smi)
	return err
}

// RetrieveStringAndReadThroughInput ...
type RetrieveStringAndReadThroughInput struct {
	RetrievalFunc   func(*ElastiCache) (string, error)
	ReadThroughFunc func() (string, error)
	QueueMessage    string
}

// RetrieveStringAndReadThrough either retrieves a string value from the cache (or database if it doesn't exist)
// and then readsthrough from the database
func RetrieveStringAndReadThrough(in RetrieveStringAndReadThroughInput) ([]byte, error) {
	var (
		err      error
		response string

		ec = NewElastiCache(true)
	)
	defer ec.Close()

	if response, err = in.RetrievalFunc(ec); err != nil && err.Error() != NilResponse {
		log.Printf("ElasiCache.Retrieval error: %v", err)
	} else if response != "" {
		err = QueueCacheReadThrough(in.QueueMessage, nil, false)
	} else {
		response, err = in.ReadThroughFunc()
	}
	return []byte(response), err
}

func generateResultSet(results interface{}) []string {
	var (
		err   error
		jsonb []byte

		resultSet = []string{}
	)

	switch rs := results.(type) {
	case []Product:
		for i, r := range rs {
			if jsonb, err = json.Marshal(r); err != nil {
				log.Printf("json.Marshal cache error: %v", err)
			}
			iString := strconv.Itoa(i)
			resultSet = append(resultSet, iString, string(jsonb))
		}
	}

	return resultSet
}

func (ec *ElastiCache) getSet(key string) (string, error) {
	result, err := ec.client.Cmd("SMEMBERS", key).List()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("[%v]", strings.Join(result, ",")), err
}

func (ec *ElastiCache) getSortedSet(key string) (string, error) {
	response, err := ec.client.Cmd("ZRANGEBYSCORE", key, zero, pinf).List()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("[%v]", strings.Join(response, ",")), nil
}

func (ec *ElastiCache) getSortedSetCount(key string) (int, error) {
	var count int
	if countVals, err := ec.client.Cmd("ZRANGEBYSCORE", key, countScore, countScore).List(); err != nil || len(countVals) == 0 {
		return 0, err
	} else if count, err = strconv.Atoi(countVals[0]); err != nil {
		return 0, err
	}
	return count, nil
}

func (ec *ElastiCache) getString(key string) (string, error) {
	response, err := ec.client.Cmd("GET", key).Str()
	return response, err
}

func (ec *ElastiCache) putHashMap(key string, resultSet []string) error {
	ec.client.PipeAppend("DEL", key)
	ec.client.PipeAppend("HMSET", key, resultSet)
	ec.client.PipeAppend("EXPIRE", key, 86400)

	var err error
	for err == nil {
		err = ec.client.PipeResp().Err
	}

	if err.Error() != emptyPipeline {
		return err
	}

	return nil
}

func (ec *ElastiCache) putSet(key string, resultSet []string) error {
	err := ec.client.Cmd("DEL", key).Err
	if err == nil && len(resultSet) > 0 {
		err = ec.client.Cmd("SADD", key, resultSet).Err
	}
	return err
}

func (ec *ElastiCache) putSortedSet(key string, resultSet []string) error {
	ec.client.PipeAppend("DEL", key)
	ec.client.PipeAppend("ZADD", key, resultSet)
	ec.client.PipeAppend("EXPIRE", key, 86400)

	var err error
	for err == nil {
		err = ec.client.PipeResp().Err
	}

	if err.Error() != emptyPipeline {
		return err
	}

	return nil
}

func (ec *ElastiCache) putString(key string, resultString string) error {
	err := ec.client.Cmd("SET", key, resultString).Err
	return err
}

func stringifyUint64Array(ids []uint64) []string {
	stringArray := []string{}
	for _, id := range ids {
		stringArray = append(stringArray, strconv.FormatUint(id, 10))
	}
	return stringArray
}

// NOTE: CATEGORIES CACHING

// GetBrands finds the brands entry in redis and returns its value
func (ec *ElastiCache) GetBrands() (string, error) {
	response, err := ec.getString("brands")
	return response, err
}

// PutBrands puts the brands into the redis brands entry
func (ec *ElastiCache) PutBrands(response string) error {
	err := ec.putString("brands", response)
	return err
}

// NOTE: CATEGORIES CACHING

// GetCategories finds the categories entry in redis and returns its value
func (ec *ElastiCache) GetCategories() (string, error) {
	response, err := ec.getString("categories")
	return response, err
}

// PutCategories puts the categories into the redis categories entry
func (ec *ElastiCache) PutCategories(response string) error {
	err := ec.putString("categories", response)
	return err
}

// NOTE: FEATURES CACHING

// GetFeatures finds the features entry in redis and returns its value
func (ec *ElastiCache) GetFeatures() (string, error) {
	response, err := ec.getString("features")
	return response, err
}

// PutFeatures puts the features into the redis features entry
func (ec *ElastiCache) PutFeatures(response string) error {
	err := ec.putString("features", response)
	return err
}

// NOTE: LISTINGS CACHING

// GetListingsByProductID finds the productListings entry in redis and returns its value
func (ec *ElastiCache) GetListingsByProductID(pidString string) (string, error) {
	response, err := ec.getString(generateProductListingsKey(pidString))
	return response, err
}

// PutListingsByProductID puts the cheapest lsitings into the redis productListings entry
func (ec *ElastiCache) PutListingsByProductID(pidString, response string) error {
	err := ec.putString(generateProductListingsKey(pidString), response)
	return err
}

func generateProductListingsKey(pidString string) string {
	return fmt.Sprintf("pls:%v", pidString)
}

// NOTE: PRODUCTS CACHING

// GetHighestOffers returns the highest offers result stored in redis and returns its value
func (ec *ElastiCache) GetHighestOffers(limit, offset int) (string, error) {
	response, err := ec.getString(generateHighestOffersKey(limit, offset))
	return response, err
}

// PutHighestOffers puts the database query results into the redis highestOffers entry
func (ec *ElastiCache) PutHighestOffers(response string, limit, offset int) error {
	err := ec.putString(generateHighestOffersKey(limit, offset), response)
	return err
}

func generateHighestOffersKey(limit, offset int) string {
	return fmt.Sprintf("ho:%v:%v", limit, offset)
}

// GetProductFilterResultsByTerms finds the filterTerms entry in redis and returns its value
func (ec *ElastiCache) GetProductFilterResultsByTerms(ft ProductFilterTerms, q string, limit, offset int) (int, string, error) {
	var (
		response string

		filterKey = generateProductFilterKey(ft, q, limit, offset)
	)

	count, err := ec.getSortedSetCount(filterKey)
	if err != nil || count == 0 {
		return count, response, err
	}

	response, err = ec.getSortedSet(filterKey)
	return count, response, err
}

// PutProductFilterResultsByTerms puts the database query results into the redis filterTerms entry
func (ec *ElastiCache) PutProductFilterResultsByTerms(ps []Product, q string, ft ProductFilterTerms, limit, offset, count int) error {
	var (
		err         error
		idsScoreSet = []string{}
		filterKey   = generateProductFilterKey(ft, q, limit, offset)
		indexKey    = filterKey + ":index"
		resultSet   = append(generateResultSet(ps), countScore, strconv.Itoa(count))
	)

	for i, v := range ps {
		idsScoreSet = append(idsScoreSet, fmt.Sprint(v.ID), fmt.Sprint(i))
	}

	if err = ec.putSortedSet(filterKey, resultSet); err != nil {
		return err
	}

	if len(idsScoreSet) > 0 {
		err = ec.putHashMap(indexKey, idsScoreSet)
	}

	return err
}

// SetProductInAllKeys ...
func (ec *ElastiCache) SetProductInAllKeys(p *Product) error {
	var (
		err   error
		score int
		pJSON []byte

		id            = strconv.FormatUint(uint64(p.ID), 10)
		indexKeys     = map[string]interface{}{}
		indexKeyArray = []string{}
		s             = util.NewScanner(ec.client, util.ScanOpts{
			Command: "SCAN",
			Pattern: "pf:*:index",
		})
	)

	if pJSON, err = json.Marshal(p); err != nil {
		return err
	}

	for s.HasNext() {
		indexKeys[s.Next()] = nil
	}

	if err = s.Err(); err != nil {
		return err
	}

	for k := range indexKeys {
		ec.client.PipeAppend("HGET", k, id)
		indexKeyArray = append(indexKeyArray, k)
	}

	for _, k := range indexKeyArray {
		filterKey := strings.TrimSuffix(k, ":index")
		if score, err = ec.client.PipeResp().Int(); err == nil {
			ec.client.PipeAppend("ZREMRANGEBYSCORE", filterKey, score, score)
			ec.client.PipeAppend("ZADD", filterKey, score, string(pJSON))
		} else if err.Error() != NilResponse {
			return err
		}
	}

	for err = nil; err == nil; {
		err = ec.client.PipeResp().Err
	}

	if err.Error() != emptyPipeline {
		return err
	}

	return nil
}

// returns the given filterTerms concatinated into a string in the format "pf:BrandIDs:SubcategoryIDs:etc..."
func generateProductFilterKey(ft ProductFilterTerms, q string, limit, offset int) string {
	sort.Slice(ft.Brands, func(i, j int) bool { return i < j })
	sort.Slice(ft.Subcategories, func(i, j int) bool { return i < j })
	sort.Strings(ft.Sizes)
	sort.Strings(ft.States)

	// the default sort_order is ascending, we want to include that in the key
	if ft.Desc == "" && ft.SortString != "" {
		ft.Desc = "asc"
	}

	filtersArray := []string{
		"pf",
		q,
		strings.Join(stringifyUint64Array(ft.Brands), "+"),
		strings.Join(stringifyUint64Array(ft.Subcategories), "+"),
		strings.Join(ft.Sizes, "+"),
		strings.Join(ft.States, "+"),
		strconv.FormatInt(ft.PriceFloor, 10),
		strconv.FormatInt(ft.PriceCeiling, 10),
		ft.SortString,
		ft.Availability,
		ft.Desc,
		strconv.Itoa(limit),
		strconv.Itoa(offset),
	}

	return strings.Join(filtersArray, ":")
}
