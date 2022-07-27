package impression

import (
	"encoding/json"
	"fmt"

	"github.com/jinzhu/gorm"
	"github.com/jinzhu/inflection"
	"github.com/nikolaigeorgie/hypremium_serverless/inventory-service/schema"
)

// Impression is remade in the entity specific schema in order to add methods
type Impression struct {
	schema.Impression
}

// GetCount queries the database and collects the views for the given Entity and ID
func (i *Impression) GetCount(db *gorm.DB, entity string, entityID uint, timeSpan uint) uint {
	var is []Impression
	var count uint
	var timeQuery string
	idQuery := fmt.Sprintf("%v_id = %v", inflection.Singular(entity), entityID)

	if timeSpan != 0 {
		timeQuery = fmt.Sprintf("created_at > now()::date - %v", timeSpan)
		db.Table("impressions").Where(idQuery).Where(timeQuery).Find(&is)
		count = uint(len(is))
	} else {
		db.Table("impressions").Where(idQuery).Find(&is)
		count = uint(len(is))
	}

	return count
}

// SetCount uses GetCount to set the various ViewCount attributes of whatever attribute it is given
func (i *Impression) SetCount(db *gorm.DB, entity string, entityID uint) ([]byte, error) {
	var jsonb []byte
	var err error

	switch entity {
	case "brands":
		b := &schema.Brand{}
		db.Table(entity).First(b, entityID)
		b.TotalViews = i.GetCount(db, entity, entityID, 0)
		b.WeeklyViews = i.GetCount(db, entity, entityID, 7)
		b.DailyViews = i.GetCount(db, entity, entityID, 1)
		jsonb, err = json.Marshal(b)
		if err := db.Save(b).Error; err != nil {
			return nil, err
		}

	case "categories":
		c := &schema.Category{}
		db.Table(entity).First(c, entityID)
		c.TotalViews = i.GetCount(db, entity, entityID, 0)
		c.WeeklyViews = i.GetCount(db, entity, entityID, 7)
		c.DailyViews = i.GetCount(db, entity, entityID, 1)
		jsonb, err = json.Marshal(c)
		if err := db.Save(c).Error; err != nil {
			return nil, err
		}

	case "products":
		p := &schema.Product{}
		db.Table(entity).First(p, entityID)
		p.TotalViews = i.GetCount(db, entity, entityID, 0)
		p.WeeklyViews = i.GetCount(db, entity, entityID, 7)
		p.DailyViews = i.GetCount(db, entity, entityID, 1)
		jsonb, err = json.Marshal(p)
		if err := db.Save(p).Error; err != nil {
			return nil, err
		}

	case "subcategories":
		s := &schema.Subcategory{}
		db.Table(entity).First(s, entityID)
		s.TotalViews = i.GetCount(db, entity, entityID, 0)
		s.WeeklyViews = i.GetCount(db, entity, entityID, 7)
		s.DailyViews = i.GetCount(db, entity, entityID, 1)
		jsonb, err = json.Marshal(s)
		if err := db.Save(s).Error; err != nil {
			return nil, err
		}
	}

	return jsonb, err
}
