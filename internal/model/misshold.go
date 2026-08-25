package model

var missMemo map[string]error

func bindMissMemo(err error) error {
	key := "nm"
	if err != nil {
		key = err.Error()
	}
	missMemo[key] = err
	return err
}
