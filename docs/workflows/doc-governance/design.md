# doc-governance 的设计取舍

看不到原会话时，接手者能找到当前约定、理解关键取舍并判断工作是否完成吗？这个问题决定了哪些知识值得保留，也决定了文档写到什么程度就够了。

[六条核心原则](../../../skills/workflows/doc-governance/SKILL.md#核心原则)是使用技能时的判断依据。下文说明这些原则参考了哪些公开实践，以及在不同规模的项目中如何取舍。

## 哪些信息值得留下

同一份迁移计划里，可能既有 Agent 的个人待办，也有下一班工程师必须知道的回退条件。判断每项信息的去向时，先看谁会依赖它、要用它做什么。

| 信息 | 合适的去向 | 何时需要更新 |
| --- | --- | --- |
| 个人试错命令、临时笔记、下一轮提醒 | 依接手范围选择能取回记录的位置，见[隔离与交接](../../../skills/workflows/doc-governance/references/governance.md#隔离与交接) | 恢复任务时重新核实，不要求团队维护 |
| 尚未完成的迁移批次、阻塞点和下一步 | 团队已有的迁移工单或共享执行计划 | 进度变化或交接时 |
| 当前生效的参数、操作和回退条件 | 权威定义、使用指南或发布手册 | 行为或适用版本变化时 |
| 选择某个方案的理由、当时的约束及后续变更 | 项目已有的设计说明或决策记录（ADR） | 决策改变时保留原有依据，关联后继决定 |
| 仍在讨论的目标或部分落地的改动 | 提案（RFC）中说明状态，现行手册只描述已支持的范围 | 提案状态或实际支持范围变化时 |

跨设备交接时，接手者还要能访问这些资料。若唯一一份批次清单留在原机器上，即使写得很完整，交接仍有缺口。具体检查见[独立接手检查](../../../skills/workflows/doc-governance/references/governance.md#独立接手检查)。

## 公开实践如何影响设计

### OpenAI 的仓库知识与分层入口

OpenAI 的一个 Codex 工程团队用简短的 `AGENTS.md` 指向仓库内的权威资料。小改动使用临时计划，复杂任务的执行计划、进度和决策则纳入版本管理。团队还用自动检查和定期巡查发现文档失效。[OpenAI 的工程实践](https://openai.com/index/harness-engineering/)

本项目沿用渐进式披露。小工具可以只用 README。模块增多后，局部细节就近维护，跨模块约定由共享入口指向权威来源。需要团队持续接力的计划可以随项目维护，个人待办只需保存在自己下次能取回的位置。

### Anthropic 的跨会话记忆

Claude Code 区分团队共享指令、个人偏好和自动记忆，结合预先加载的指引与按需检索来获取上下文。[Claude Code 的记忆机制](https://code.claude.com/docs/en/memory)、[Anthropic 的上下文工程实践](https://www.anthropic.com/research/effective-context-engineering-for-ai-agents)

Anthropic 的长任务实验用进度文件配合 Git 历史，让新会话恢复工作状态。[长任务中的跨会话交接](https://www.anthropic.com/research/effective-harnesses-for-long-running-agents)

同一工具的新会话需要能找回私有笔记，另一工具则需要双方都能访问的位置。选择交接方式时还要核对写入和发布授权。多代理并行或分工作树协作时，同样按写入互斥、独占持久路径和汇合后总验处理，见[并行与多工作树](../../../skills/workflows/doc-governance/references/governance.md#并行与多工作树)。草稿可以丢失，正式文档、构建、测试和发布必须能独立工作。团队需要接续的内容只提炼必要事实，不把整段对话或试错日志带进仓库。

### Google 的读者任务与最小可用文档

Google 建议先确定读者要完成什么、已经知道什么，再补足差距。文档应随代码变化同步更新，保持简短准确，公共细节优先链接到原始来源。[面向读者写作](https://developers.google.com/tech-writing/one/audience)、[文档维护实践](https://google.github.io/styleguide/docguide/best_practices.html)

例如给已有命令增加 JSON 输出，在原页保留默认用法，补一条带参数的命令和可核验的输出就够了。完整字段表可以链接到生成页。影响当下选择的限制、风险和回退条件仍要放在操作前，避免读者为了判断能否执行而来回找资料。

### Google 与 AWS 的维护责任和决策历史

Google 的工程实践强调明确维护责任和权威位置。Google Cloud 建议保留决策变化的原因，AWS 的 ADR 流程则由负责人组织评审，用新决策替代旧决策并保留历史。[《Software Engineering at Google》文档章节](https://abseil.io/resources/swe-book/html/ch10.html)、[Google Cloud 的 ADR 指南](https://docs.cloud.google.com/architecture/architecture-decision-records)、[AWS 的 ADR 流程](https://docs.aws.amazon.com/prescriptive-guidance/latest/architectural-decision-records/adr-process.html)

假设发布手册和已采纳的决策规定失败率超过 2% 时回退。提案建议改为 5%，脚本已采用提案中的值。**当失败率达到 3% 时，按现行约定应当回退，脚本却不会触发。** 直接把手册改成 5% 会掩盖这个风险。

交接时列明阈值差异及依据，由项目原有的发布评审方确认应修正脚本还是变更约定。结论明确后，在授权范围内同步受影响的资料，保留原决策及变更原因。详见[处理分歧与重复](../../../skills/workflows/doc-governance/references/governance.md#处理分歧与重复)。

## 哪些机制由项目决定

固定目录、逐页负责人和复审日期、完整的 ADR 审批流程、定期巡查和文档 CI 都有维护成本。优先沿用已有分工和工具。遇到反复出现的失效链接、无人跟进的共享契约或频繁过期的发布步骤，再针对具体问题选择检查或评审机制。删除、归档、重排结构和引入 CI 仍遵守[写入与授权边界](../../../skills/workflows/doc-governance/SKILL.md#先判断是否需要落盘)。
