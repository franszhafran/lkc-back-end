package commons

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"github.com/franszhafran/lkc-back-end/lib/log"
)

type JSONMiliTime time.Time

func (t *JSONMiliTime) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		return t.UnmarshalText(string(v))
	case string:
		return t.UnmarshalText(v)
	case time.Time:
		*t = JSONMiliTime(v)
	case nil:
		*t = JSONMiliTime{}
	default:
		return fmt.Errorf("cannot sql.Scan() JSONMiliTime from: %#v", v)
	}

	return nil
}

func (t JSONMiliTime) Value() (driver.Value, error) {
	return driver.Value(time.Time(t).Format(TimeMilliFormat)), nil
}

func (t *JSONMiliTime) UnmarshalText(value string) error {
	dd, err := time.Parse(TimeMilliFormat, value)
	if err != nil {
		return err
	}

	*t = JSONMiliTime(dd)

	return nil
}

func (JSONMiliTime) GormDataType() string {
	return "TIMESTAMP"
}

func (t JSONMiliTime) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("\"%s\"", time.Time(t).Format(TimeMilliFormat))), nil
}

func (t *JSONMiliTime) UnmarshalJSON(b []byte) (err error) {
	s := strings.Trim(string(b), "\"")
	if s == "null" {
		*t = JSONMiliTime(time.Time{})
		return
	}

	nt, err := time.Parse(TimeMilliFormat, s)
	if err != nil {
		log.Error(err, err.Error())
		err = InvalidTimeFormat
		return
	}

	*t = JSONMiliTime(nt)

	return err
}

func (jt JSONMiliTime) String() string {
	return time.Time(jt).Format("2006-01-02T15:04:05.999Z")
}
