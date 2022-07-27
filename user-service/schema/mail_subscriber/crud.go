package mail_subscriber

import (
	"encoding/json"
	"fmt"

	"github.com/jinzhu/gorm"
)

// Create is used to create a record in the database
func (ms *MailSubscriber) Create(db *gorm.DB, jsonb []byte) ([]byte, error) {
	if err := json.Unmarshal(jsonb, ms); err != nil {
		return nil, err
	}

	if db.NewRecord(ms) {
		if err := db.Create(ms).Error; err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("a mail subscriber already exists for this email")
	}

	if err := db.First(ms).Error; err != nil {
		return nil, err
	}

	jsonb, _ = json.Marshal(ms)

	return jsonb, nil
}
