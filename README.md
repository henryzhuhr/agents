# Agents

## 快速开始

查看此仓库中所有可用的技能

```bash
npx skills add henryzhuhr/agents --list
```

## 技能列表

### 🐹 go-app-skeleton

[go-app-skeleton](./skills/go-app-skeleton/SKILL.md) 用于规划、创建和审查 Go 项目骨架，覆盖命令行工具、Worker、RESTful API、其他 HTTP 服务、gRPC 和单仓库多服务。附带可运行的 Gin + gRPC 示例。

```bash
npx skills add henryzhuhr/agents --copy --agent claude-code -y --skill go-app-skeleton
```

### cpp-app-skeleton

- [cpp-app-skeleton](skills/cpp-app-skeleton/SKILL.md) 提供 C++20 + CMake 项目模板，含 Linux 和 Windows 交叉编译预设，支持 CLI、静态库、动态库、可安装 SDK、定时 Worker 和可嵌入引擎。

```bash
npx skills add henryzhuhr/agents --skill cpp-app-skeleton
```

### 🐍 python-app-skeleton

[python-app-skeleton](./skills/python-app-skeleton/SKILL.md) 用 uv 管理 Python 项目的依赖和锁文件，提供 CLI 与批处理、纯库、FastAPI 用户查询服务和定时 Worker 四个独立模板。按需扩展数据库、Redis、消息队列、gRPC 或 uv workspace。

```bash
npx skills add henryzhuhr/agents --skill python-app-skeleton
```
