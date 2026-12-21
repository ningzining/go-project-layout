package xerr

var (
	// UserAlreadyExist 用户已存在
	ErrUserAlreadyExist = &XError{HTTP: 400, Code: "FailedOperation.UserAlreadyExist", Message: "User already exist."}
	// ErrUserNotExist 用户不存在
	ErrUserNotExist = &XError{HTTP: 400, Code: "FailedOperation.UserNotExist", Message: "User not exist."}
	// ErrPassword 密码错误
	ErrPassword = &XError{HTTP: 400, Code: "FailedOperation.ErrPassword", Message: "Password error"}
	// ErrUserAlreadyDisabled 用户已禁用
	ErrUserAlreadyDisabled = &XError{HTTP: 400, Code: "FailedOperation.UserAlreadyDisabled", Message: "User already disabled"}
)
