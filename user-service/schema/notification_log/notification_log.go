package notification_log

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/jinzhu/gorm"
	"github.com/nikolaigeorgie/hypremium_serverless/user-service/schema"
)

// NotificationLog is remade in the entity specific schema in order to add methods
type NotificationLog struct {
	schema.NotificationLog
}

// ByUserID returns all notification log entries by user id
func (nl *NotificationLog) ByUserID(db *gorm.DB, uid string, offset uint64, limit uint64, startKey uint64) ([]byte, error) {
	var (
		count   uint
		endKey  uint
		err     error
		jsonb   []byte
		nls     []NotificationLog
		results map[string]interface{}
	)

	db = db.Where("user_id = ?", uid).Order("id desc")

	if startKey != 0 {
		if limit == 0 {
			limit = 20
		}

		if err = db.Find(&nls).Count(&count).Error; err != nil {
			return nil, err
		} else if err = db.Where("id > ?", startKey).Limit(limit).Find(&nls).Error; err != nil {
			return nil, err
		}

		results = map[string]interface{}{
			"count":   count,
			"limit":   limit,
			"results": nls,
		}
	} else {
		paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
		results = paginator.Query(&nls)
	}

	if len(nls) > 0 {
		endKey = nls[len(nls)-1].ID
	}

	db.Table("notification_logs").Where("user_id = ? AND viewed = ?", uid, false).Count(&count)
	results["unviewed"] = count
	results["end_key"] = endKey

	jsonb, _ = json.Marshal(results)

	return jsonb, nil
}

// ViewMultiple sets the viewed attribute of multiple notification_logs to true and returns them paginated.
func (nl *NotificationLog) ViewMultiple(db *gorm.DB, idsString string, offset uint64, limit uint64) ([]byte, error) {
	var jsonb []byte
	var nls []NotificationLog
	var count uint
	idStrings := strings.Split(idsString, "+")
	cleandb := db

	ids := make([]uint64, len(idStrings))
	for i, value := range idStrings {
		id, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}

	db.Table("notification_logs").Where("id in (?)", ids).Updates(map[string]interface{}{"viewed": true})
	db = db.Where("id in (?)", ids).Order("id desc")
	paginator := &schema.Paginator{DB: db, Offset: offset, Limit: limit}
	results := paginator.Query(&nls)

	cleandb.Table("notification_logs").Where("user_id = ? AND viewed = ?", nls[0].UserID, false).Count(&count)
	results["unviewed"] = count

	jsonb, _ = json.Marshal(results)

	return jsonb, nil
}
