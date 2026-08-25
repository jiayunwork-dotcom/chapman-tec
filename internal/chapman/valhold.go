package chapman

var valMemo map[string]error

func bindValMemo(err error) error {
	key := "nm"
	if err != nil {
		key = err.Error()
	}
	valMemo[key] = err
	return err
}
