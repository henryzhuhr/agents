// Package user 实现用户业务用例，例如查询用户资料。
// 用例接收标准库的 context.Context，通过仓储接口读取数据，并返回业务模型或错误。
// HTTP 和 gRPC 入口都可以调用这些用例。
package user
