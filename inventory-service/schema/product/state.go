package product

import (
	"encoding/json"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/qor/transition"
)

// GetState get current state from
func (p Product) GetState() string {
	return p.State
}

// SetState set state to Stater, just set, won't save it into database
func (p *Product) SetState(name string) {
	p.State = name
}

// TriggerEvent is used to trigger a state machine event for this entity.
func (p *Product) TriggerEvent(db *gorm.DB, idString string, event string) ([]byte, error) {
	psm := initStates()
	id, err := strconv.ParseUint(idString, 10, 32)
	if err != nil {
		return nil, err
	}

	db.First(p, id)
	psm.Trigger(event, p, db)

	if err := db.Save(p).Error; err != nil {
		return nil, err
	}

	db.Preload("Listings").Preload("Subcategory.Category").Preload("Brand").First(p)
	jsonb, _ := json.Marshal(p)

	return jsonb, nil
}

func initStates() *transition.StateMachine {
	psm := transition.New(&Product{})
	psm.Initial("pending")
	psm.State("rejected")
	psm.State("approved")
	psm.Event("approve").To("approved").From("pending")
	psm.Event("reject").To("rejected").From("pending")
	psm.Event("resubmit").To("pending").From("rejected")
	return psm
}
