//go:build !external

package shared

import "database/sql"

type OptionalText = sql.NullString
