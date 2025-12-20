package utils

// HandleError is a utility function that will panic if the given error is not nil.
func HandleError(err error, isPanic bool) {
	if err != nil {
		if isPanic {
			panic(err)
		}
		println(err.Error())
	}
}

// // DuplicateFieldError provides structured context for unique-constraint violations.
// type DuplicateFieldError struct {
// 	Field   string
// 	Message string
// 	Detail  string
// }

// func (e *DuplicateFieldError) Error() string {
// 	if e.Field == "" {
// 		return e.Message
// 	}
// 	return e.Field + ": " + e.Message
// }

// // ParseUniqueConstraintError inspects errors from PostgreSQL/GORM and returns
// // a friendly duplicate-field error when a unique constraint is violated.
// func ParseUniqueConstraintError(err error) (*DuplicateFieldError, bool) {
// 	var pgErr *pgconn.PgError
// 	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
// 		field := guessFieldFromConstraint(pgErr.ConstraintName)
// 		msg := "duplicate value violates unique constraint"
// 		if field != "" {
// 			msg = field + " already exists"
// 		}
// 		return &DuplicateFieldError{Field: field, Message: msg, Detail: pgErr.Detail}, true
// 	}

// 	if errors.Is(err, gorm.ErrDuplicatedKey) {
// 		return &DuplicateFieldError{Message: "duplicate value violates unique constraint"}, true
// 	}

// 	return nil, false
// }

// func guessFieldFromConstraint(name string) string {
// 	n := strings.ToLower(name)
// 	switch {
// 	case strings.Contains(n, "email"):
// 		return "email"
// 	case strings.Contains(n, "schema"):
// 		return "schema"
// 	case strings.Contains(n, "name"):
// 		return "name"
// 	default:
// 		return ""
// 	}
// }
