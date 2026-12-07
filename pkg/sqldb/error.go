package sqldb

// Filter detects a database error and returns its application-level equivalent.
type Filter func(err error) (bool, error)

// CatchDBErr returns the first mapped error, or err unchanged when no filter matches.
func CatchDBErr(errMap []Filter, err error) error {
	for _, filter := range errMap {
		check, trueErr := filter(err)
		if check {
			return trueErr
		}

	}

	return err
}
