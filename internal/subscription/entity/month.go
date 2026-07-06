package entity

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	monthLayout = "01-2006"
)

type Month struct {
	value time.Time
}

func ParseMonth(raw string) (Month, error) {
	value, err := time.Parse(monthLayout, raw)
	if err != nil {
		return Month{}, fmt.Errorf("parse month: %w", err)
	}

	return Month{value: value}, nil
}

func (m *Month) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("unmarshal month: %w", err)
	}

	value, err := ParseMonth(raw)
	if err != nil {
		return err
	}

	*m = value

	return nil
}

func NewMonth(t time.Time) Month {
	return Month{value: time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)}
}

func (m Month) Time() time.Time {
	return m.value
}

func (m Month) String() string {
	return m.value.Format(monthLayout)
}

func (m Month) Before(other Month) bool {
	return m.value.Before(other.value)
}

func (m Month) After(other Month) bool {
	return m.value.After(other.value)
}
