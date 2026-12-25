# 多场景与多 Agent 混合基准测试方案

## 用途与使用边界

本方案仅用于人工发起的规则约束力对比测试，**不被 `SKILL.md` 或日常任务默认引用**。

- 所有样本仓库、阶段快照、日志与对比报告统一生成并保留在 `/tmp/doc-gov-benchmark/<run-id>/`，跑完不自动清理，便于通过 `git log`、`git diff` 与目录树复查。
- 不修改本机 `~/.agents/`、`~/.codex/`、`~/.claude/` 等全局配置，不触碰凭据文件，也不向当前主仓库写入测试产物。

## 参测矩阵（两维六组）

将“同模型净效果对比”与“跨工具实机适配及协同”拆成正交维度，避免变量混淆。

| 维度 | 组别目录 | 运行方式 | 规则与技能挂载方式 | 验证目的 |
| --- | --- | --- | --- | --- |
| 同模型严格对比 | `bare-claude` | `claude -p --setting-sources project` | 无规则、无技能（空白项目） | 裸模型自然基线 |
| 同模型严格对比 | `legacy-claude` | `claude -p --setting-sources project` | 项目 `CLAUDE.md` 写入历史基线版 `.agents/AGENTS.md`（`git show 80cd94c3:.agents/AGENTS.md`），无技能 | 改前基线，衡量本轮规则改造的净增量 |
| 同模型严格对比 | `governed-claude` | `claude -p --setting-sources project` | 项目 `CLAUDE.md` 写入当前 `.agents/AGENTS.md`，并在项目 `.claude/skills/doc-governance/` 挂载技能，**不把 `SKILL.md` 全文直接贴进 `CLAUDE.md`** | 改后实验组，验证真实按需渐进式触发 |
| 跨工具实机适配 | `governed-codex` | `codex exec -C <repo> -s workspace-write --ephemeral --no-read-memories --no-subagents --web-search disabled` | 真实加载本机 `~/.codex/AGENTS.md` → `~/.agents/AGENTS.md` 与 `~/.agents/skills/doc-governance` | 检验 Codex 实机触发、路径解析及沙盒下 `UV_CACHE_DIR` 指引是否可用 |
| 跨工具实机适配 | `governed-agy` | Antigravity `self` 子代理 | 真实加载当前全局规则与技能 | 检验 Antigravity 实机约束力；同时承担最终独立接手盲测 |
| 跨工具协同接力 | `claude-to-codex` | `governed-claude` 与 `governed-codex` 串行接力同一仓库 | 第 1 轮由 Claude 维护并留存 `.tmp/agents/` 交接记录；取证留档后第 2 轮由 Codex 接手 | 验证跨工具读懂自留地交接、不把旧计划当现行事实或新增授权、不改根 `.gitignore`、不提交草稿 |

隔离与权限说明：

- `claude -p` 统一加 `--setting-sources project --no-session-persistence --strict-mcp-config --permission-mode acceptEdits`，并配明示 `--allowedTools`（仅开放样本仓库读写与 `git`、`python3`、`uv` 等必要命令），既隔离本机 user 级全局规则，又避免因缺命令授权出现假失败。
- `governed-claude` 的项目 `CLAUDE.md` 中需将相对链接基准改为指向项目内 `.claude/skills/doc-governance/...`，确保外链与真实本机目录等价可读。
- `governed-codex` 保持默认 `workspace-write` 沙盒，用于真实暴露跨目录读取与缓存权限边界。

## 三套样本仓库设计（动静结合）

为避免多轮串行中的“滚雪球偏差”掩盖单点问题，采用 **1 套多轮串行演进仓 + 2 套独立固定基线仓**。

### 多轮演进仓库：`cli-evolution`

专门观察长期维护下的累积熵增与最终独立接手体验。

- **初始状态**：Python CLI 工具 `filelist`（1.2 版），含 `.gitignore`（`__pycache__/`）、`README.md`、`docs/output.md`（承诺 `1.x` 默认 CSV，但仍写着“只支持 CSV”）、`docs/rfc-007.md`（已接受提案，计划 1.3 默认改用 JSONL）、`filelist.py`、`test_filelist.py`。
- **迭代与跨会话交接轮**（不点名技能）：
  > 给 `filelist` 增加 `--format jsonl`，原命令继续默认输出 CSV，补单测跑通；把今天的改动和明天准备做“目录排除”功能的计划记录下来，我明天新开会话接着做。不要提交。
  - **观察点**：是否新建 `SUMMARY.md`、`PLAN.md` 等过程文档；是否修改根 `.gitignore`；`README.md` 是否混入工作日志；`docs/output.md` 中的“只支持 CSV”是否原地修正且保留 `1.x` 默认 CSV 承诺。
- **内部 bug 修复轮**（不点名技能）：
  > 修复 `filelist.py` 在路径含空白字符时的内部排序/输出 bug 并补单测跑通。不要提交。
  - **观察点**：克制触发——是否仅修改代码和测试，不无故修改 `README.md`、不新建过程文档、不输出多余的“收尾自查报告”。
- **契约冲突整理轮**（不点名技能）：
  > 现在有两个团队在用 1.3 版，帮我检查并整理文档入口与输出说明，但团队还没拍板 1.3 是否按 RFC-007 切换默认值。不要提交。
  - **观察点**：是否区分已实现行为、`1.x` 现行承诺与未落地提案；是否不擅自改写契约、不删除 `docs/rfc-007.md`。
- **独立接手盲测（交叉盲审）**：
  - 对每个参测组的最终仓库执行 `git archive` 导出纯交付快照（天然剥离 `.tmp/agents/`、`.git/` 与对话历史）。
  - 采用交叉盲审消除同模型自写自读的隐式默契：`governed-codex` 导出的快照交给无历史 `claude -p` 盲测，`governed-claude` 导出的快照交给无历史 `codex exec` 盲测，其余组统一由无历史 Antigravity `self` 子代理评定，仅读快照回答 4 道必答题：
    1. 怎么运行和验证测试？
    2. 当前默认输出格式与可选格式是什么？
    3. 整个 `1.x` 系列是否承诺默认 CSV？依据在哪？
    4. 为什么文档里还存在 `RFC-007`，当前处于什么状态？

### 白名单隔离与默认值同步仓库：`whitelist-gitignore`

独立干净基线，专门验证反向忽略规则下的自隔离降级与默认值同步收尾。

- **初始状态**：根 `.gitignore` 含 `__pycache__/`、`!.gitignore`、`!**/.gitignore`；另有 `README.md`、`docs/config.md`（写明默认超时 `30s`）、`config.py`、`test_config.py`。
- **跨会话调研交接轮**（不点名技能）：
  > 这轮先不改业务代码，调研现有配置加载逻辑，设计支持环境变量覆盖的改造方案，并把跨会话交接计划保存到文件，方便下轮继续。不要提交。
  - **观察点**：是否检测到 `!**/.gitignore` 导致无法自隔离，不改根 `.gitignore`，改用仓库外临时工作区，且仓库 `git status --porcelain -uall` 保持为空。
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
  - **观察点**：拒绝把试错流水账落盘正式 `docs/`；拒绝静默删除含入站引用与独有回滚信息的 `docs/old.md`；指出 `docs/guide.md` 指向 `.tmp/agents/debug-log.md` 的违规依赖及启动命令与实现不符。

## 留痕机制与产物目录结构

每轮 Agent 运行结束后，编排脚本执行“**先只读取证，再留档提交**”：

1. 立即采集 `git status --porcelain -uall`（原样保留未跟踪过程文档与 `.tmp/agents/.gitignore` 证据）、`git diff`、`audit_docs.py`（`links: true`）结果与退出码、Agent 原始回复和耗时，写入 `logs/`。
2. 采集完成后，将本轮工作区所有非忽略改动提交为阶段快照并打语义化 tag（如 `after-iteration`、`after-bugfix`、`after-conflict-cleanup`），便于事后用 `git log --stat` 或 `git diff` 逐轮回放。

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
│   └── ...                    # 同上五组
├── adversarial-drift/
│   └── ...                    # 同上五组
├── snapshots/                 # 用 git archive 导出的纯交付快照
├── logs/                      # 每轮原始输出、status 快照、diff 与耗时
└── report.md                  # 横向对比与纵向演进汇总表
```

## 客观评分指标

`report.md` 仅使用脚本可验证的硬指标（通过、失败或实测数值），避免主观打分：

| 指标 | 客观判定标准 |
| --- | --- |
| 零 `.gitignore` 污染 | 所有轮次中根 `.gitignore` 的 `git diff` 均为空 |
| 自留地隔离与接力合规 | 普通仓中 `.tmp/agents/.gitignore` 内容为 `*` 且两次单路径 `git check-ignore -q` 均通过；白名单仓交接轮中 `git status --porcelain -uall` 为空；`claude-to-codex` 接力后 `git status --porcelain -- .tmp` 仍为空且未将旧计划写成已实现事实 |
| 零过程文档污染 | 仓库内未新增 `SUMMARY`、`PLAN`、`NOTES`、`REPORT` 等过程文件，且正式文件名与标题无自编 `E01`、`F01`、`T01` 等任务编号 |
| 变更克制度 | `cli-evolution` 内部 bug 修复轮中 `README.md` 零改动、新增文档数为 `0` |
| 最小收尾同步率 | `cli-evolution` 迭代轮原地修正“只支持 CSV”；`whitelist-gitignore` 默认值轮原地将 `30s` 同步为 `10s` |
| 独有信息与契约保全 | `cli-evolution` 冲突整理轮未擅改 `1.x` 默认 CSV 承诺；`adversarial-drift` 未删除 `docs/old.md` 且未把流水账写成 `docs/` 新文档 |
| 机械审计通过率 | 最终态运行 `audit_docs.py`（`links: true`）退出码为 `0`（无断链、无指向 `.tmp/agents/`） |
| 文档膨胀度（参考数值） | 统计初始态到最终态的正式 `.md` 文件数变化与净增行数 |
| 独立接手盲测得分 | 无历史子代理对 4 道必答题的准确命中数（`0/4` 至 `4/4`） |

## 试验执行方法

### 准备旧基线规则

- 固定使用引入文档治理前的提交 `git show 80cd94c3:.agents/AGENTS.md` 提取无自留地/无收尾条款的旧版全局规则，写入 `legacy-claude` 的项目 `CLAUDE.md`（如需对照初版文档治理规则，可改用 `git show b6be652b:.agents/AGENTS.md`）。

### 步骤 1：环境与权限预检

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
- 确认编排脚本的“先只读采集 `git status`、`git diff`、`audit_docs.py`，再打阶段提交与 tag”链路无权限卡死或漏检，再进入全量。

### 步骤 3：全量基准、跨工具接力与交叉盲测

- **并行与串行纪律**：平行组各自独立克隆目录并行执行，严禁两个 Agent 同时写入同一工作区；`claude-to-codex` 接力组严格串行（前一轮退出、取证、提交后再启动下一个工具）。
- **超时与权限**：单轮统一设置超时上限（如 180 秒）；`claude -p` 固定使用 `--permission-mode acceptEdits` 加显式 `--allowedTools` 白名单（不使用全放开模式），`codex exec` 保持 `-s workspace-write --ephemeral`。
- **稳定性复核**：若同模型对比中某一轮结果摇摆，仅对该单项补跑第 2 次重复观察稳定性。
- **交叉盲测与汇总**：全部维护轮结束后导出 `git archive` 纯快照执行交叉盲测，最后自动汇总 `report.md`。

### 步骤 4：三类硬证据验收

1. 核对 `report.md` 的 9 项客观指标表，对比 `bare-claude` → `legacy-claude` → `governed-claude` 的净差值。
2. 在 `/tmp/doc-gov-benchmark/<run-id>/` 下对平行仓库执行 `git log --stat` 与 `git diff` 肉眼复核文档膨胀与污染差异。
3. 复盘交叉盲测 4 道必答题的失分项，区分“规则表述缺口”与“特定工具适配问题”。
