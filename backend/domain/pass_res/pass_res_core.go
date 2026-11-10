package pass_res

const NoLoginRequired int64 = 0 // 特殊值，表示不需要登录和身份认证
const LoginRequired int64 = 100 // 特殊值，表示需要登录和身份认证，但不需要特定权限
const AdminOnly int64 = 200     // 特殊值，表示需要管理员权限
