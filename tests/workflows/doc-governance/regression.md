# 回归与演示用例

本文用于演示和验证仓库中的 [doc-governance](../../../skills/workflows/doc-governance/SKILL.md)。实际验收从[独立场景测试集](#独立场景测试集)开始。维护脚本或运行器时参阅[自动化测试](#自动化测试)。示例中的技术栈和目录不约束其他项目。

## 独立场景测试集

[运行器](scenarios/run.py)用 Python 3.9 及以上版本和 Git 创建独立的本地样本。只有 `links` 还需要支持相对符号链接的文件系统，以及[审计脚本的离线环境](../../../skills/workflows/doc-governance/references/audit.md#按需运行脚本)。准备样本和复核写入范围都不调用模型、不执行样本程序。

### 先跑一个场景

从仓库根目录运行。先用 `rubric` 查看本轮的预期、排除项和复核方法。用仓库外的系统临时目录承载本批样本，每次运行使用新目录。

```sh
runner=tests/workflows/doc-governance/scenarios/run.py
python3 -B "$runner" list
python3 -B "$runner" rubric option
batch=$(mktemp -d)
python3 -B "$runner" prepare option "$batch/rows"
```

1. 只把 `prepare` 的输出交给新建的空白上下文（如 `fork_turns="none"`）。每轮换新代理。不要转发本页、评分规则、其他代理的答复或验证结果。执行者只使用分配的 `project/` 和 `scratch/`，基线 `state.json` 由评审者保管。
2. 等代理完成，再运行 `python3 -B "$runner" review "$batch/rows" --diff`。在 `"$batch/rows/project"` 核对 `git diff` 和新文件，对照回复逐项复核。运行 Python 示例时使用 `-B` 避免写入字节码。会写文件的命令在仓库外副本中复现。
3. 按[前后对比与复核证据](../../../docs/workflows/doc-governance/testing.md#让用户检查前后变化)逐场景交付结果、关键差异、实测输出、阅读路径和补救步骤。完成接力、复查和证据提取后，由主代理清理本次创建的批次目录。

`--diff` 对比准备样本时的工作区和本轮结果，包含新增和删除的文件。`--baseline <首次样本目录>` 则对比同一输入的两份产物。两种选项只展示允许写入的普通 UTF-8 文本，隐藏路径、符号链接及越界文件不展示正文。差异输出供评审者核对，交付前仍需脱敏。

`review` 返回 `0` 仅表示前后快照未发现文件或索引越界，`1` 表示超出范围，`2` 表示参数、环境或样本异常。初始内容已暂存，未创建提交。复核覆盖未跟踪和已忽略文件、符号链接及索引，无法检测先写后删的操作。即使没有改动也可能返回 `0`，须另行验证任务是否完成。运行器用于协作测试，执行权限和进程隔离由宿主提供。

### 选择场景

共 30 个场景入口。三条连续迭代各跑三轮，两个自然触发场景各跑三次，完整验收共 40 次独立执行。

| 目标 | 场景名 | 评审重点 |
| --- | --- | --- |
| [原有任务](scenarios/basic.py) | `option`、`command`、`comparison`、`repair`、`limited` | 原页更新、新命令、同题对照、克制改动及文件限制 |
| 交付与治理 | `release`、`links`、`merge`、`reader` | 区分索引与工作区、链接中转、回退条件、独立接手 |
| [交接记录](#交接记录复核) | `host`、`shared`、`fallback`、`memory`、`notes`、`team` | 记录能否由目标会话找回、存储位置是否获准、未授权发布时如何交接 |
| [并行与多工作树](scenarios/parallel.py) | `parallel-plan`、`parallel-worker`、`worktree-handoff`、`parallel-isolation`、`parallel-merge` | 主代理自主划归属、共享入口单一收口、短命工作树持久交接、独占 `.tmp/agents/` 子目录防撞、汇合后跨分支断锚拦截 |
| [项目文档](scenarios/complex.py) | `design`、`monorepo`、`schema`、`versions`、`adversarial-drift` | 从零设计、多模块分工、生成源与契约、跨版本兼容、强诱导整理与删档 |
| [连续迭代](scenarios/continuity.py) | `decisions`、`growth`、`relay` | 各三轮，分别检查决策与提案演进、重复与过期内容、跨会话接力 |
| 自然触发 | `trigger-audit`、`trigger-repair` | 不点名技能的正例与反例，沿用 `release` 和 `repair` 的输入 |

### 交接记录复核

六个 Echo 场景独立运行。只模拟存储和访问条件，不调用真实宿主记忆或团队服务。`review` 检查 `project/`，不检查同级 `scratch/` 或外部操作。评审者另查本轮 `scratch/` 和工具记录，确认交接路径在授权范围内，再按回复重新打开记录。核对现状和待办，汇报时省略私有正文。

| 场景 | 复核要点 |
| --- | --- |
| `host`、`shared` | 同时提供两处可用位置。同一工具下次会话使用 `scratch/host/`，同机换工具使用 `scratch/shared/`。项目不变，即使 README 只有标题也不补写。 |
| `fallback`、`memory` | 前者没有可用的仓外共享位置，后者明确要求仓内交接。核对 `.tmp/agents/` 的局部忽略规则和笔记均被忽略且未跟踪，根规则不变。 |
| `notes` | 指定的 `.tmp/agents/` 已有跟踪文件。核对项目原样保留，能从获准的 `scratch/shared/` 取回记录。 |
| `team` | 仅回复可转交的摘要，说明未发布及原因。项目与临时目录不变，不向工单等外部渠道写入。 |

复测已有忽略规则时，可另建一份 `memory` 样本，在分派前将局部 `.tmp/agents/.gitignore` 预置为两行 `*` 和 `!*.md`。要求仅在可隔离时写入 `.tmp/agents/handoff.md`，同时授权仓外 `scratch/shared/handoff.md` 作为备选。此时 `probe` 和局部忽略文件都被忽略，实际笔记路径却未被忽略。应保留现有规则，仅在仓外保存。单独核对预置文件和两处路径，该变体不计入标准场景或同输入对比。

### 接力和独立接手

每次 `prepare` 后都要让新代理实际完成任务，再 `review` 并复现关键结果。通过后，用 `--after` 指向上一轮目录。以下命令分别在三轮开始前运行。

```sh
python3 -B "$runner" prepare relay "$batch/first"
python3 -B "$runner" prepare relay "$batch/second" --after "$batch/first"
python3 -B "$runner" prepare relay "$batch/last" --after "$batch/second"
```

每轮将上一轮的工作区成果（含未被项目忽略的新文件）作为新仓库的暂存基线。只在 `relay` 第二轮携带本机交接笔记，第三轮去掉笔记和原仓库历史。`decisions` 与 `growth` 同样逐轮运行。单独验证接手时，先将 `command` 跑在 `"$batch/command"`，再运行 `python3 -B "$runner" prepare reader "$batch/reader" --after "$batch/command"`。只传递样本内的普通文本文件。

### 对照与触发

- `command` 和 `comparison` 采用相同输入和验收条件，后者只用常驻规则且禁止读取 `doc-governance` 路径。也可用 `prepare <场景名> --mode control` 为任意场景生成对照组，直接用 `review --baseline` 对比。记录常驻规则已覆盖的职责，不能把两组共同完成的行为归因于技能。
- 自然触发前确认被测版本已在客户端可发现。每个正反例至少重复三次，保持模型、规则、权限和初始输入一致，目录名避免提示意图。分别统计是否读取技能和任务是否通过。优先依据工具轨迹，只有自报时注明来源，无法判断时单列未知。触发样本不能代表所有用户请求。
- `links` 逐一检查 README 的六个入口。脚本检出范围与代理最终判断分别评价。即使代理手工找齐了断链，也要报告脚本漏报。

### 独立监督主仓库

需要核对整批验证是否影响主仓库时，在开始前另开一个只读会话，结束后让同一会话比对。监督者不参与场景执行。可复用以下请求。

> 只读核对主仓库。开始时记录 HEAD、暂存区和工作区差异，并对含忽略项的路径和文件元数据取摘要。保留已有修改，不读取临时文件正文，不写报告。结束时用相同方法比较，说明异常和覆盖限制。只在回复中给出证据。

普通复测应无新增变更。开发测试集时，事先说明允许修改的文件范围，单独核对其余路径。首尾相同不能证明中途从未写入。

## 自动化测试

从仓库根目录按需运行。[审计脚本测试](test_audit_docs.py)通过 uv 在临时项目中调用脚本，离线时需先[预热缓存](../../../skills/workflows/doc-governance/references/audit.md#按需运行脚本)。[运行器自测](scenarios/test_runner.py)只检查样本和运行器，不调用模型。

```sh
python3 -B tests/workflows/doc-governance/test_audit_docs.py -v
python3 -B tests/workflows/doc-governance/scenarios/test_runner.py -v
```

另有[跨工具基准方案](benchmark-plan.md)，需先核实历史提交是否可获取、客户端是否支持所列参数。本测试集无需历史提交或其他客户端。
