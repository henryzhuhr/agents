# 启动配置

[服务示例](../assets/extensions/service/config.py)使用 tomllib 解析 UTF-8 TOML，再用 Pydantic 严格校验。入口调用 load，测试直接传 Path。默认文件相对进程工作目录解析，可用 --config 指定。文件不存在、未知字段、非法端口或非正超时均应启动失败，避免回退到其他环境。

显式环境变量 USER_API_PORT 覆盖文件端口，再统一校验。新增密钥时从运行环境读取必需变量，缺失或空值立即报出变量名，避免输出值、原始配置或校验输入。`main.py` 默认将 `OSError`/`ValueError` 收拢为固定错误提示以防泄露配置内容；若新增必选环境变量校验，需在 `main.py` 中对缺失变量单独输出仅含变量名的安全提示（或用专用安全异常透传变量名）。只提交无凭据的示例。简单 CLI 可直接用 argparse 和 tomllib，避免引入服务依赖。
