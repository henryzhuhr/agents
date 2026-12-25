# CLI 与批处理

仅需单个参数时使用入口页的最小 CLI。需要批处理时，用[批处理版 cli.py](../assets/extensions/batch/cli.py)替换最小 cli.py，并加入 [test_batch.py](../assets/extensions/batch/test_batch.py)，同步修改测试导入，保留原 CLI 测试和命令映射。

示例按行读取 UTF-8 数据。用 `python-app --file - --json` 从 stdin 读取，或传入文件路径。把结果写入 stdout，把诊断与摘要写入 stderr。批量 JSON 每行一个对象，可逐条消费。解析失败退出 2，执行失败退出 1，成功退出 0。消费端需检查最终状态，失败前可能已有部分输出。

单一动作优先保留位置参数。需要多个动作时用 argparse.add_subparsers(required=True)，子解析器用 set_defaults 绑定处理函数。需要配置时由入口显式加载，见[配置](config.md)。

写入外部系统时先明确幂等键、提交边界和重跑策略。按批提交后再写检查点，仅对瞬时错误有限重试。需要周期调度时见 [Worker](worker.md)。
