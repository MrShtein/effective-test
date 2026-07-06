package converter

import (
	"database/sql"
	"time"
)

func StringFromNullString(s sql.NullString) string {
	if s.Valid {
		return s.String
	}

	return ""
}

func StringPointerFromNullString(s sql.NullString) *string {
	if s.Valid {
		return new(s.String)
	}

	return nil
}

func IntFromNullInt64(i sql.NullInt64) int {
	if i.Valid {
		return int(i.Int64)
	}

	return 0
}

func TimeFromNullTime(t sql.NullTime) time.Time {
	if t.Valid {
		return t.Time
	}

	return time.Time{}
}

func TimePointerFromNullTime(t sql.NullTime) *time.Time {
	if t.Valid {
		return new(t.Time)
	}

	return nil
}
