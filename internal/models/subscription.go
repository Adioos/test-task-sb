package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const monthYearLayout = "01-2006"

// MonthYear представляет календарный месяц (день всегда 1-е число) для
// дат начала/окончания подписки, сериализуется в JSON как "MM-YYYY".
type MonthYear time.Time

func (m MonthYear) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(m).Format(monthYearLayout) + `"`), nil
}

func (m *MonthYear) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	if s == "" || s == "null" {
		*m = MonthYear{}
		return nil
	}
	parsed, err := ParseMonthYear(s)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

// ParseMonthYear парсит строку вида "MM-YYYY" (например, из query-параметра).
func ParseMonthYear(s string) (MonthYear, error) {
	t, err := time.Parse(monthYearLayout, s)
	if err != nil {
		return MonthYear{}, fmt.Errorf("невалидное значение %q, ожидается формат MM-YYYY: %w", s, err)
	}
	return MonthYear(t), nil
}

func (m MonthYear) Value() (driver.Value, error) {
	return time.Time(m), nil
}

func (m *MonthYear) Scan(value any) error {
	if value == nil {
		*m = MonthYear{}
		return nil
	}
	t, ok := value.(time.Time)
	if !ok {
		return fmt.Errorf("MonthYear: unsupported scan type %T", value)
	}
	*m = MonthYear(t)
	return nil
}

func (m MonthYear) String() string {
	return time.Time(m).Format(monthYearLayout)
}

// Subscription — подписка пользователя на платный сервис.
type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   MonthYear  `json:"start_date"`
	EndDate     *MonthYear `json:"end_date,omitempty"`
}
