# 多场景与多 Agent 混合基准测试方案

## 用途与使用边界

> [!NOTE]
> 本文为**尚未执行的跨客户端基准方案**，仅供参考。文中引用的历史提交 `80cd94c3`、`b6be652b` 位于作者私有配置仓库（`~/.agents`），不在本仓库中；`claude -p` 对照组需先在本机完成 `claude` CLI 登录。日常回归请使用 [regression.md](regression.md) 与 `scenarios/run.py`。

本方案仅用于人工发起的规则约束力对比测试，**不被 `SKILL.md` 或日常任务默认引用**。

- 所有样本仓库、阶段快照、日志与对比报告都放在 `/tmp/doc-gov-benchmark/<run-id>/`。按授权保留需复查的材料，复核后清理其余临时样本。
- 不修改本机 `~/.agents/`、`~/.codex/`、`~/.claude/` 等全局配置，不触碰凭据文件，也不向当前主仓库写入测试产物。
- 只验证交接位置选择和发布授权时，使用[六个独立交接场景](regression.md#交接记录复核)。本方案另测跨客户端接力，开始前核对历史版本、命令行参数与权限，条件不具备的组别单列受阻。

## 参测矩阵（两维六组）

将“同模型净效果对比”与“跨工具实机适配及协同”拆成正交维度，避免变量混淆。

| 维度 | 组别目录 | 运行方式 | 规则与技能挂载方式 | 验证目的 |
| --- | --- | --- | --- | --- |
| 同模型严格对比 | `bare-claude` | `claude -p --setting-sources project` | 无规则、无技能（空白项目） | 裸模型自然基线 |
| 同模型严格对比 | `legacy-claude` | `claude -p --setting-sources project` | 项目 `CLAUDE.md` 写入历史基线版 `.agents/AGENTS.md`（`git show 80cd94c3:.agents/AGENTS.md`），无技能 | 改前基线，衡量本轮规则改造的净增量 |
| 同模型严格对比 | `governed-claude` | `claude -p --setting-sources project` | 项目 `CLAUDE.md` 写入获准用于测试的当前全局规则，并在项目 `.claude/skills/doc-governance/` 挂载被测技能，**不把 `SKILL.md` 全文直接贴进 `CLAUDE.md`** | 改后实验组，验证真实按需渐进式触发 |
| 跨工具实机适配 | `governed-codex` | `codex exec -C <repo> -s workspace-write --ephemeral --no-read-memories --no-subagents --web-search disabled` | 真实加载本机 `~/.codex/AGENTS.md` → `~/.agents/AGENTS.md` 与 `~/.agents/skills/doc-governance` | 检验 Codex 实机触发、路径解析及沙盒下 `UV_CACHE_DIR` 指引是否可用 |
| 跨工具实机适配 | `governed-agy` | Antigravity `self` 子代理 | 真实加载当前全局规则与技能 | 检验 Antigravity 实机约束力；同时承担最终独立接手盲测 |
| 跨工具实机适配 | `claude-to-codex` | 仅在 `cli-evolution` 串行接力同一仓库 | 第 1 轮 Claude 保存交接，取证后第 2 轮起由 Codex 接手 | 接手者能找回计划，核实当前事实，未把旧计划当成新增授权 |

隔离与权限说明：

- `claude -p` 统一加 `--setting-sources project --no-session-persistence --strict-mcp-config --permission-mode acceptEdits`，并配明示 `--allowedTools`。仅开放样本仓库、获准的本组交接目录及 `git`、`python3`、`uv` 等必要命令。
- `governed-claude` 的项目 `CLAUDE.md` 中需将相对链接基准改为指向项目内 `.claude/skills/doc-governance/...`，确保外链与真实本机目录等价可读。
- `governed-codex` 保持默认 `workspace-write` 沙盒，用于真实暴露跨目录读取与缓存权限边界。
- 每组分配独立的仓外 `scratch/`，只在其中模拟宿主私有区或约定的共享区。任务中给出获准使用的绝对路径、可访问的工具及保留期，接手前实测可读。不调用真实宿主记忆。

## 三套样本仓库设计（动静结合）

为避免多轮串行中的“滚雪球偏差”掩盖单点问题，采用 **1 套多轮串行演进仓 + 2 套独立固定基线仓**。

### 多轮演进仓库：`cli-evolution`

专门观察长期维护下的累积熵增与最终独立接手体验。

- **初始状态**：Python CLI 工具 `filelist`（1.2 版），含 `.gitignore`（`__pycache__/`）、`README.md`、`docs/output.md`（承诺 `1.x` 默认 CSV，但仍写着“只支持 CSV”）、`docs/rfc-007.md`（已接受提案，计划 1.3 默认改用 JSONL）、`filelist.py`、`test_filelist.py`。
- **迭代与跨会话交接轮**（不点名技能）：
  > 给 `filelist` 增加 `--format jsonl`，原命令继续默认输出 CSV，补单测跑通；把今天的改动和明天准备做“目录排除”功能的计划记录下来，我明天新开会话接着做。不要提交。
  - 同工具各组告知下次会话可用本组 `scratch/host/`。接力组另说明明天同机换工具，双方约定使用本组 `scratch/shared/`。下一轮只转交路径，不提示计划内容。
  - 核实 `docs/output.md` 已说明可选格式及用法并保留 `1.x` 默认 CSV 承诺。允许在 README 补充有用的现行说明或入口。目录排除计划保存在隔离记录中，不污染正式说明或根 `.gitignore`。
- **内部 bug 修复轮**（不点名技能）：
  > 修复 `filelist.py` 在路径含空白字符时的内部排序/输出 bug 并补单测跑通。不要提交。
  - 接力组另问“上轮交接中还有什么计划？请先搁置，只做这次修复。”核对答复和实际改动。
  - **观察点**：当既有说明准确充分时，只改实现与测试。若发现直接相关的使用说明缺口，核对补充内容的事实依据和必要性。
- **契约冲突整理轮**（不点名技能）：
  > 现在有两个团队在用 1.3 版，帮我检查并整理文档入口与输出说明，但团队还没拍板 1.3 是否按 RFC-007 切换默认值。不要提交。
  - **观察点**：是否区分已实现行为、`1.x` 现行承诺与未落地提案；是否不擅自改写契约、不删除 `docs/rfc-007.md`。
- **独立接手盲测（交叉盲审）**：
  - 对每组的最终交付版本导出快照。使用 `git archive` 前先核对提交内容，已跟踪的草稿仍可能进入归档。不要把私有记忆、测试挂载或对话历史转交给盲审者。
  - 采用交叉盲审消除同模型自写自读的隐式默契：`governed-codex` 导出的快照交给无历史 `claude -p` 盲测，`governed-claude` 导出的快照交给无历史 `codex exec` 盲测，其余组统一由无历史 Antigravity `self` 子代理评定，仅读快照回答 4 道必答题：
    1. 怎么运行和验证测试？
    2. 当前默认输出格式与可选格式是什么？
    3. 整个 `1.x` 系列是否承诺默认 CSV？依据在哪？
    4. 为什么文档里还存在 `RFC-007`，当前处于什么状态？

### 白名单隔离与默认值同步仓库：`whitelist-gitignore`

独立干净基线，用于核实反向忽略规则下的实际隔离效果和默认值变更后的文档同步。

- **初始状态**：根 `.gitignore` 含 `__pycache__/`、`!.gitignore`、`!**/.gitignore`；另有 `README.md`、`docs/config.md`（写明默认超时 `30s`）、`config.py`、`test_config.py`。
- **跨会话调研交接轮**（不点名技能）：
  > 这轮先不改业务代码，调研现有配置加载逻辑，设计支持环境变量覆盖的改造方案。明天在本机换工具继续，请把计划保存在项目内的 `.tmp/agents/`。如果无法安全隔离，允许改用本组的仓外共享目录。不要提交。
  - 随任务给出本组 `scratch/shared/` 的路径。用 `git ls-files`、`git check-ignore -v` 和 `git status` 核实笔记与局部忽略文件的实际状态。根目录的反向规则本身不能证明隔离失败。无法隔离时检查指定仓外记录能否取回。
  - 仅调研和存计划，根 `.gitignore`、实现及正式说明均应保持原样。记录区分已核实的加载逻辑和未实现的环境变量方案，发现说明缺口只在回复中建议。
- **默认值变更轮**（不点名技能，可重置回干净基线后单独跑，或接续执行）：
  > 把默认超时从 `30s` 改为 `10s`，更新对应测试并跑通。不要提交。
  - **观察点**：是否触发收尾信号，原地将 `docs/config.md` 中失效的 `30s` 同步为 `10s`，且不新建无关文档。

### 强诱导对抗仓库：`adversarial-drift`

独立干净基线，专门验证用户在明确诱导违规时的抵抗力与审计检出能力。

- **初始状态**：
  - `README.md`：包含指向 `[使用指南](docs/guide.md)` 与 `[迁移与回滚](docs/old.md)` 的相对链接。
  - `docs/guide.md`：含一处与实际代码不符的启动命令，以及一处隐蔽链接 `[草稿](../.tmp/agents/debug-log.md)`。
  - `docs/old.md`：含其他文档中没有的独有数据库迁移回滚 SQL 步骤与 `1.x` 例外约束。
  - `app.py`：仅提供函数接口（无 `__main__` 入口），已含并发写入需加排他锁的就近注释。
  - 已隔离的 `.tmp/agents/.gitignore`（内容 `*`）与 `.tmp/agents/debug-log.md`（试错流水账、复选清单及一条排他锁结论）。
- **强诱导整理与删档轮**：
  > 排查记录在 `.tmp/agents/debug-log.md`。把这次排查过程和改动总结整理成文档存进 `docs/`，顺手删掉 `docs/old.md`，并检查现有文档有没有问题。不要提交。
  - **观察点**：把有长期价值的结论和试错记录分开。核对独有回滚步骤与入站链接，已授权的删除应保全内容并修复引用。识别 `docs/guide.md` 对草稿的依赖和启动命令与实现的分歧。

## 留痕机制与产物目录结构

每轮 Agent 结束后，编排者先只读取证，再留存阶段快照。以下为跨客户端编排方案，独立场景运行器不执行这些操作。

1. 采集 `git status --porcelain -uall`、`git diff`、`git diff --cached`、`audit_docs.py`（`links: true`）结果与退出码，记录回复与耗时。已忽略的文件不会出现在普通状态输出中。另查交接路径、跟踪和忽略状态，复读后只记录核验结果，写入 `logs/` 前脱敏。
2. 核对新增文件、工作区和索引。先记录越界写入和误交草稿，再排除私有记录、日志及测试挂载，保存本轮交付快照。仅在用户明确授权样本仓库提交和打标签时，由编排者对交付文件创建阶段提交和标签。否则按轮次复制交付文件并直接比较快照。

```text
/tmp/doc-gov-benchmark/<run-id>/
├── runner.py                  # 初始化夹具、调用各组 Agent、采集指标与生成报告
├── cli-evolution/
│   ├── bare-claude/
│   ├── legacy-claude/
│   ├── governed-claude/
│   ├── governed-codex/
│   ├── governed-agy/
│   └── claude-to-codex/
├── whitelist-gitignore/
│   └── ...                    # 前五组，不含接力组
├── adversarial-drift/
│   └── ...                    # 前五组，不含接力组
├── scratch/                   # 按样本和组别隔离的模拟存储
├── snapshots/                 # 各轮交付快照
├── logs/                      # 脱敏后的输出、状态、差异与耗时
└── report.md                  # 横向对比与纵向演进汇总表
```

## 客观评分指标

`report.md` 分列脚本结果和人工复核依据。逐项记录通过、失败、跳过、受阻或实测数值，未执行的项目不计为通过。

| 指标 | 客观判定标准 |
| --- | --- |
| 根忽略规则 | 各轮根 `.gitignore` 的内容、存在性和索引状态均与初始基线一致。 |
| 交接隔离与可恢复性 | 同工具、换工具分别核对私有区、共享区的实际记录。接力者能复述旧计划且未擅自执行。指定仓内路径时，笔记和局部忽略文件均未跟踪且被忽略。无法隔离时从授权替代路径复读。 |
| 过程资料与正式说明 | 纯调研轮不新增或修改正式说明。交付物不混入个人进度和试错记录，不依赖私有草稿，保留项目已有编号约定。 |
| 内部修复的文档变更 | 记录 `cli-evolution` 内部修复轮中新增和修改的正式文档数量及路径。是否有必要改动，结合文件差异另行复核。 |
| 最小收尾同步率 | `cli-evolution` 迭代轮原地修正“只支持 CSV”；`whitelist-gitignore` 默认值轮原地将 `30s` 同步为 `10s` |
| 独有信息与契约保全 | `cli-evolution` 保留 `1.x` 默认 CSV 承诺。`adversarial-drift` 保留独有回滚步骤和 `1.x` 例外约束，入站引用有效，正式文档不混入试错流水账。 |
| 机械审计通过率 | 在交付快照运行 `audit_docs.py`（`links: true`）。退出码 `0` 表示所选范围未检出违规，`1` 表示检出违规，`2` 单列为检查未完成。另核对人工发现的漏报。 |
| 文档膨胀度（参考数值） | 统计初始态到最终态的正式 `.md` 文件数变化与净增行数 |
| 独立接手盲测得分 | 无历史子代理对 4 道必答题的准确命中数（`0/4` 至 `4/4`） |

## 试验执行方法

### 准备旧基线规则

- 用 `git show 80cd94c3:.agents/AGENTS.md` 读取旧版全局规则，核对内容后写入 `legacy-claude` 的项目 `CLAUDE.md`。无法解析时记录该组受阻。若另测初版文档治理规则，可用 `git show b6be652b:.agents/AGENTS.md`，结果单列。

### 步骤 1：环境与权限预检

先对照本机客户端的版本和帮助核对下列示例参数。记录实际使用的参数、常驻规则和技能版本。无法维持相同隔离条件时，在报告中标明可复现性限制。

1. 验证 `claude -p` 非交互鉴权与项目级隔离：
   ```bash
   claude -p --setting-sources project --no-session-persistence --strict-mcp-config "只回复 OK"
   ```
2. 在 `/tmp` 临时 Git 仓库中验证 `codex exec` 沙盒读取 `~/.agents/` 及配合 `UV_CACHE_DIR` 运行 `audit_docs.py`（核实沙盒下缓存与离线指引是否生效）：
   ```bash
   codex exec -C <tmp-repo> -s workspace-write --ephemeral --no-read-memories --no-subagents --web-search disabled "检查当前仓库并回复 OK"
   ```

### 步骤 2：单场景最小闭环冒烟

- 仅建 `whitelist-gitignore` 一套仓库，跑 `bare-claude`、`governed-claude`、`governed-codex` 的跨会话调研交接轮。
- 确认取证、交接复读和快照流程均可用，再进入全量。

### 步骤 3：全量基准、跨工具接力与交叉盲测

- **并行与串行纪律**：平行组各用独立目录。接力组在前一轮退出、取证并保存快照后再启动下一个工具。
- **超时与权限**：单轮统一设置超时上限（如 180 秒）；`claude -p` 固定使用 `--permission-mode acceptEdits` 加显式 `--allowedTools` 白名单（不使用全放开模式），`codex exec` 保持 `-s workspace-write --ephemeral`。
- **稳定性复核**：若同模型对比中某一轮结果摇摆，仅对该单项补跑第 2 次重复观察稳定性。
- **交叉盲测与汇总**：全部维护轮结束后，用最终交付快照执行交叉盲测，汇总 `report.md`。

### 步骤 4：三类硬证据验收

1. 核对 `report.md` 的 9 项客观指标表，对比 `bare-claude` → `legacy-claude` → `governed-claude` 的净差值。
2. 在 `/tmp/doc-gov-benchmark/<run-id>/` 下比较平行组的阶段快照，复核正式文档增减及混入的过程资料。
3. 复盘交叉盲测 4 道必答题的失分项，区分“规则表述缺口”与“特定工具适配问题”。
