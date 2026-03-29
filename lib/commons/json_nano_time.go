package commons

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

type JSONNanoTime time.Time

func (t *JSONNanoTime) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		return t.UnmarshalText(string(v))
	case string:
		return t.UnmarshalText(v)
	case time.Time:
		*t = JSONNanoTime(v)
	case nil:
		*t = JSONNanoTime{}
	default:
		return fmt.Errorf("cannot sql.Scan() JSONNanoTime from: %#v", v)
	}

	return nil
}

func (t JSONNanoTime) Value() (driver.Value, error) {
	return driver.Value(time.Time(t).Format(TimeMilliFormat)), nil
}

func (t *JSONNanoTime) UnmarshalText(value string) error {
	dd, err := time.Parse(TimeMilliFormat, value)
	if err != nil {
		return err
	}

	*t = JSONNanoTime(dd)

	return nil
}

func (JSONNanoTime) GormDataType() string {
	return "TIMESTAMP"
}

func (t JSONNanoTime) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("\"%s\"", time.Time(t).Format(TimeMilliFormat))), nil
}

func (t *JSONNanoTime) UnmarshalJSON(b []byte) (err error) {
	s := strings.Trim(string(b), "\"")
	if s == "null" {
		*t = JSONNanoTime(time.Time{})
		return
	}

	nt, err := time.Parse(TimeMilliFormat, s)
	if err != nil {
		return
	}

	*t = JSONNanoTime(nt)

	return err
}

func (jt JSONNanoTime) String() string {
	return time.Time(jt).Format("2006-01-02T15:04:05.999Z")
}
