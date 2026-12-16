# 初始化与裁剪

先核对目标目录是否已有文件。空目录使用对应模板，已有项目按文件合并，保留已有入口、配置与锁文件。手工起步可运行 `uv init --package --build-backend uv`，复制模板后无需重复初始化。

例如把 python-app 改成 report-tool，先确认分发名、命令名和导入名没有冲突。将 project.name 改为 report-tool，目录改为 src/report_tool，把 project.scripts 中的键和目标改为 `report-tool = "report_tool.cli:main"`。同步所有导入、测试、配置环境变量前缀和 README。包名应是合法 Python 标识符，避免 logging、json 等标准库名称。搜索旧名称，运行 uv lock 后检查变更，再从项目外验证安装后的命令。

只保留用得到的入口、依赖与测试。单个命令用函数即可，增加子命令时再拆分解析与业务。替换示例业务时一并替换示例测试、对外契约和文档。独立发布的入口分别建包，按需共享纯业务模块。
