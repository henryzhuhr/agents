# doc-governance 文档治理

`doc-governance` 帮助 Agent 随项目变更维护使用说明、核对契约与实现，并检查接手者能否脱离原会话继续工作。

## 使用技能

首次使用可查看[安装命令](../../../README.md#快速开始)。日常维护从 [SKILL.md](../../../skills/workflows/doc-governance/SKILL.md) 开始，先确认本次任务允许修改哪些内容。

| 你要解决的问题 | 阅读入口 |
| --- | --- |
| 新增功能该更新哪一页，何时需要单独成篇？ | [选择最小落点](../../../skills/workflows/doc-governance/references/governance.md#先找最小落点) |
| 如何检查说明是否准确、链接是否有效？ | [只读审计](../../../skills/workflows/doc-governance/references/audit.md) |
| 换人或跨设备接手时，还缺哪些资料？ | [独立接手检查](../../../skills/workflows/doc-governance/references/governance.md#独立接手检查) |

## 测试与验证

- **检查测试结果**时，查看[前后对比与复核证据](testing.md#让用户检查前后变化)。每轮都应展示改动前后的内容、实际命令输出和判定依据。
- **完整验收**时，复制[多智能体验收任务](testing.md#多智能体完整验收)给主代理。按[场景与次数](testing.md#如何安排并行与接力)逐轮使用独立上下文。
- **局部复测**时，按[改动范围](testing.md#按改动选择验证范围)选场景。可参考[订单接口示例](testing.md#验证技能能否修正订单接口说明)复核实际交付，或运行[自动化测试](testing.md#运行自动化测试)检查工具。
- [回归与演示用例](../../../tests/workflows/doc-governance/regression.md)提供场景清单、接力步骤和对照方法。需要比较不同客户端时，另见[跨工具基准方案](../../../tests/workflows/doc-governance/benchmark-plan.md)。

## 设计与历史评估

- [设计取舍](design.md)解释哪些知识值得长期保留、如何区分私人草稿与团队交接资料，以及怎样处理契约分歧。
- [历史评估](evaluation.md)记录特定版本的实测结果、已知限制和未验证范围。

## 可选：在项目 AGENTS.md 接入日常触发

通过 `npx skills add` 安装技能不会带走作者个人的全局规则。如果希望 Agent 在日常改动代码、接口或配置时主动维护文档，可在项目根 `AGENTS.md` 加入简短的常驻指引：

```markdown
- 随代码、接口、配置或操作流程变更主动同步受影响的使用说明；纯调研或规划任务不改写正式文档。
- 涉及文档结构、交接检查或只读审计时，加载 `doc-governance` 技能。
```
