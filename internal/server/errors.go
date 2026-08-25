package server

import "errors"

var errScenarioMissing = errors.New("请求体缺少 scenario 字段")
