package util

import (
	"database/sql/driver"
	"time"
)

type HTime struct {
	time.Time
}

func (t *HTime) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	if v, ok := value.(time.Time); ok {
		*t = HTime{Time: v}
		return nil
	}
	return nil
}

func (t HTime) Value() (driver.Value, error) {
	if t.Time.IsZero() {
		return nil, nil
	}
	return t.Time, nil
}

func (t HTime) IsValid() bool {
	return !t.Time.IsZero()
}
