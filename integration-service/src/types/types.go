package types

// IntegrationProfile is the definition of an IntegrationProfile datatype
type IntegrationProfile struct {
	SellerProfileID uint64 `dynamodbav:"sellerProfileID" json:"seller_profile_id"`
	ShopifyID       string `dynamodbav:"shopifyID,omitempty" json:"shopify_id"`
	EbayID          string `dynamodbav:"ebayID,omitempty" json:"ebay_id"`
}

// HTTPResponse is the definition of the universal HTTP Response object
type HTTPResponse struct {
	Data   interface{} `json:"data"`
	Count  uint64      `json:"count,omitempty"`
	Limit  uint64      `json:"limit,omitempty"`
	Offset uint64      `json:"offset,omitempty"`
}
