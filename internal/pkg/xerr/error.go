package xerr

/**
常用通用固定错误
*/

type XError struct {
	HTTP    int
	Code    string
	Message string
}

func (e *XError) Error() string {
	return e.Message
}

func (e *XError) SetMessage(msg string) *XError {
	c := *e
	c.Message = msg
	return &c
}

// Decode 尝试从 err 中解析出业务错误码和错误信息.
func Decode(err error) (int, string, string) {
	if err == nil {
		return OK.HTTP, OK.Code, OK.Message
	}

	switch typed := err.(type) {
	case *XError:
		return typed.HTTP, typed.Code, typed.Message
	default:
	}

	// 默认返回未知错误码和错误信息. 该错误代表服务端出错
	return InternalServerError.HTTP, InternalServerError.Code, err.Error()
}
