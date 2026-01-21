package xerr

// OK 成功
const OK = 200

/**(前3位代表业务,后三位代表具体功能)**/

// Error 全局错误吗
const ServerCommonError = 100001
const RequestBindError = 100002
const RequestParamError = 100003
const TokenExpireError = 100004
const TokenGenerateError = 100005
const DBError = 100006

// 用户模块
