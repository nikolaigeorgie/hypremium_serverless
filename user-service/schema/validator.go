package schema

import (
	"github.com/asaskevich/govalidator"
)

// BeforeSave ..
func (nl *NotificationLog) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(nl); !ok {
		return err
	}
	return nil
}

// BeforeSave ..
func (sp *SellerProfile) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(sp); !ok {
		return err
	}
	return nil
}

// BeforeSave ..
func (u *User) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(u); !ok {
		return err
	}
	return nil
}

// BeforeSave ..
func (us *UserSettings) BeforeSave() error {
	if ok, err := govalidator.ValidateStruct(us); !ok {
		return err
	}
	return nil
}
