package sqldb

type Filter func(err error) (bool, error)

func CatchDBErr(errMap []Filter, err error) error {
	for _, filter := range errMap {
		check, trueErr := filter(err)
		if check {
			return trueErr
		}

	}

	return err
}