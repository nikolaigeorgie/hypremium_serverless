package schema

import (
	"github.com/asaskevich/govalidator"
)

// BeforeSave ..
func (a *Address) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(a); !ok {
		return err
	}
	return nil
}

// BeforeSave ..
func (is *InboundShipment) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(is); !ok {
		return err
	}
	return nil
}

// BeforeSave ..
func (o *Order) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(o); !ok {
		return err
	}
	return nil
}

// BeforeSave ..
func (os *OutboundShipment) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(os); !ok {
		return err
	}
	return nil
}
