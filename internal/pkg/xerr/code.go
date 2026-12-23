package xerr

var (
	// OK 表示请求成功
	OK = &XError{HTTP: 200, Code: "OK", Message: ""}

	// InternalServerError 表示所有未知的服务器端错误.
	InternalServerError = &XError{HTTP: 500, Code: "InternalError", Message: "Internal server error."}

	// ErrPageNotFound 表示路由不匹配错误.
	ErrPageNotFound = &XError{HTTP: 404, Code: "ResourceNotFound.PageNotFound", Message: "Page not found."}

	// ErrInvalidParameter 表示参数校验失败.
	ErrInvalidParameter = &XError{HTTP: 400, Code: "InvalidParameter", Message: "Parameter verification failed."}

	// ErrBind 表示参数绑定错误.
	ErrBind = &XError{HTTP: 400, Code: "InvalidParameter.BindError", Message: "Error occurred while binding the request body to the struct."}

	// ErrSignToken 表示签发 JWT Token 时出错.
	ErrSignToken = &XError{HTTP: 401, Code: "AuthFailure.SignTokenError", Message: "Error occurred while signing the JSON web token."}

	// ErrTokenInvalid 表示 JWT Token 格式错误.
	ErrTokenInvalid = &XError{HTTP: 401, Code: "AuthFailure.TokenInvalid", Message: "Token was invalid."}

	// ErrUnauthorized 表示请求没有被授权.
	ErrUnauthorized = &XError{HTTP: 401, Code: "AuthFailure.Unauthorized", Message: "Unauthorized."}

	// ErrForbidden 表示请求被拒绝访问.
	ErrForbidden = &XError{HTTP: 403, Code: "AuthFailure.Forbidden", Message: "Forbidden."}
)
