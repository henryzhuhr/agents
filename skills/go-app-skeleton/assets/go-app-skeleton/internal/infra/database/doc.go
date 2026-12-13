// Package database 初始化 MySQL 连接池并提供数据库健康检查。
// 应用启动时通过本包获取连接，仓储复用该连接。应用退出时负责关闭连接池。
package database
