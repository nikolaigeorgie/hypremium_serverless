package schema

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/asaskevich/govalidator"
	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
)

// PhotoObject is a helper struct for validating PhotoObjectArrays
type PhotoObject struct {
	Title string `valid:"required"`
	URL   string `valid:"required,url"`
}

// init initializes custom validation struct tags
func init() {
	govalidator.CustomTypeTagMap.Set("photoarray", govalidator.CustomTypeValidator(func(i interface{}, context interface{}) bool {
		var pa []string
		jsonb, _ := i.(postgres.Jsonb).Value()
		err := json.Unmarshal(jsonb.([]byte), &pa)
		if err != nil {
			log.Printf("Unmarshal error: %v", err.Error())
			return false
		}
		for _, v := range pa {
			if !govalidator.IsURL(v) {
				return false
			}
		}
		return true
	}))

	govalidator.CustomTypeTagMap.Set("photoobjectarray", govalidator.CustomTypeValidator(func(i interface{}, context interface{}) bool {
		var ps []PhotoObject
		jsonb, _ := i.(postgres.Jsonb).Value()
		err := json.Unmarshal(jsonb.([]byte), &ps)
		if err != nil {
			log.Printf("Unmarshal error: %v", err.Error())
			return false
		}
		for _, v := range ps {
			b, _ := govalidator.ValidateStruct(v)
			if !b {
				return false
			}
		}
		return true
	}))

	govalidator.CustomTypeTagMap.Set("idarray", govalidator.CustomTypeValidator(func(i interface{}, context interface{}) bool {
		var ids []uint
		jsonb, _ := i.(postgres.Jsonb).Value()
		if err := json.Unmarshal(jsonb.([]byte), &ids); err != nil {
			log.Printf("Unmarshal error: %v", err.Error())
			return false
		}
		return true
	}))
}

// BeforeSave ..
func (b *Brand) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(b); !ok {
		return err
	}
	return nil
}

// AfterSave ..
func (b *Brand) AfterSave() error {
	err := QueueCacheReadThrough("brands", nil, true)
	return err
}

// BeforeSave ..
func (c *Category) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(c); !ok {
		return err
	}
	return nil
}

// AfterSave ..
func (c *Category) AfterSave() error {
	err := QueueCacheReadThrough("categories", nil, true)
	return err
}

// BeforeSave ..
func (f *Feature) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(f); !ok {
		return err
	}
	return nil
}

// AfterSave ..
func (f *Feature) AfterSave() error {
	err := QueueCacheReadThrough("features", nil, true)
	return err
}

// BeforeSave ..
func (l *Listing) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(l); !ok {
		return err
	}
	return nil
}

// AfterSave ..
func (l *Listing) AfterSave() error {
	err := QueueCacheReadThrough("cheapest_listings", []byte(fmt.Sprintf("{\"PIDString\":\"%v\"}", l.ProductID)), true)
	return err
}

// BeforeSave ..
func (o *Offer) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(o); !ok {
		return err
	}
	return nil
}

// BeforeSave ..
func (p *Product) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(p); !ok {
		return err
	}
	return nil
}

// AfterUpdate ..
func (p *Product) AfterUpdate(tx *gorm.DB) error {
	ec := NewElastiCache(false)
	defer ec.Close()

	if err := tx.Preload("Brand").Preload("Subcategory.Category").First(p).Error; err != nil {
		return err
	}
	title := strings.Replace(strings.Replace(p.Name, "®", "", -1), "/", " ", -1)
	tsVector := strings.ToLower(title) + " " + strings.ToLower(p.Brand.Name) + " " + strings.ToLower(p.Subcategory.Name) + " " + strings.ToLower(p.Subcategory.Category.Name)
	if err := tx.Model(p).UpdateColumn("search_vector", tsVector).Error; err != nil {
		return err
	}
	if err := ec.SetProductInAllKeys(p); err != nil {
		return err
	}

	return nil
}

// BeforeSave ..
func (r *Release) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(r); !ok {
		return err
	}
	return nil
}

// BeforeSave ..
func (s *Subcategory) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(s); !ok {
		return err
	}
	return nil
}
