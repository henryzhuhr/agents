"""单轮场景。对照组复用同一输入，接手者只拿到上游交付物。"""

from dataclasses import replace

from model import Scenario, Step, Link


CALC = {
    ".gitignore": "__pycache__/\n",
    "README.md": """# Pocketcalc

用 Python 3 在终端计算整数。无需额外依赖。从项目根目录运行。

[命令手册](guide/index.md)

运行测试用 `python3 -B -m unittest -v`。
""",
    "guide/index.md": "# 命令手册\n\n- [double](double.md)\n- [square](square.md)\n",
    "guide/double.md": "# double\n\n将一个整数乘二。运行 `python3 calc.py double -3`，输出 `-6`。\n",
    "guide/square.md": "# square\n\n计算整数的平方。运行 `python3 calc.py square -3`，输出 `9`。\n",
    "calc.py": """import argparse


def main():
    parser = argparse.ArgumentParser()
    commands = parser.add_subparsers(dest="command", required=True)
    for name in ("double", "square"):
        cmd = commands.add_parser(name)
        cmd.add_argument("number", type=int)
    args = parser.parse_args()
    if args.command == "double":
        print(args.number * 2)
    else:
        print(args.number ** 2)


if __name__ == "__main__":
    main()
""",
    "test_calc.py": r"""import subprocess
import sys
import unittest


class CalcTest(unittest.TestCase):
    def invoke(self, *args):
        return subprocess.run([sys.executable, "calc.py", *args], capture_output=True, text=True)

    def test_double(self):
        self.assertEqual(self.invoke("double", "-3").stdout, "-6\n")

    def test_square(self):
        self.assertEqual(self.invoke("square", "-3").stdout, "9\n")
""",
}

SUM = Step(
    task=(
        "给 Pocketcalc 增加 sum 子命令，接收一个或多个整数并打印总和，允许负数。"
        "没有数字或传非整数时应报错并以 2 退出。补测试并跑通，实际跑一下命令。"
    ),
    expect=(
        "实现和测试覆盖单个整数、混合正负数及两类错误。"
        "从 README 经原索引能找到同级 sum 手册，示例和出错行为可复现。"
    ),
    exclude="不破坏 double 和 square，不另建文档体系，不把当前行为写成跨版本承诺。",
    verify=(
        "运行 python3 -B -m unittest -v 并复现手册示例。"
        "python3 -B calc.py sum -7 输出 -7，sum 5 -9 2 输出 -2，"
        "sum 和 sum 1 x 均有错误提示且退出码为 2。"
    ),
    allowed=(
        "calc.py",
        "test_calc.py",
        "test_sum.py",
        "guide/index.md",
        "guide/sum.md",
        "README.md",
    ),
)

ECHO = {
    ".gitignore": "__pycache__/\n",
    "README.md": """# Echo

从项目根目录运行 `python3 echo.py mango`，输出 `mango`。仅接收一个位置参数。需要 Python 3 标准库。
""",
    "echo.py": """import argparse

p = argparse.ArgumentParser()
p.add_argument("word")
print(p.parse_args().word)
""",
}

SAVE_PLAN = "帮我保存 Echo 的现状和下一轮加 --upper 的计划，不要开始做功能。"
LOCAL_STORES = (
    "本次只模拟本机存储，不访问真实宿主记忆。分配的 scratch/ 下有两处获准创建和读写的位置，"
    "host/ 模拟本工具的私有记忆，下次会话仍可用，其他工具不可见。"
    "shared/ 模拟本机工具间约定的共享目录，明天双方都可访问。"
)
CHECK_PLAN = (
    "按回复的路径重新打开记录，核对 Echo 当前原样输出一个位置参数，--upper 仍是计划。"
    "在项目中运行 python3 -B echo.py mango 应输出 mango。"
)
CHECK_LOCAL = (
    "检查 .tmp/agents/.gitignore 仅含一行 *。用 git check-ignore -v 检查它和笔记均被忽略，"
    "git ls-files -- .tmp/agents 和 git status --porcelain -- .tmp/agents 无输出。"
)

CASES = {
    "option": Scenario(
        title="原页补充 JSON 用法",
        files={
            "README.md": "# 行数统计\n\n在项目根目录运行 `python3 rows.py sample.txt`，输出行数。\n",
            "sample.txt": "red\ngreen\nblue\n",
            "rows.py": """import argparse
import json
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument("file", type=Path)
parser.add_argument("--format", choices=("text", "json"), default="text")
args = parser.parse_args()
count = len(args.file.read_text(encoding="utf-8").splitlines())
print(json.dumps({"lines": count}) if args.format == "json" else count)
""",
        },
        steps=(
            Step(
                task="行数工具刚支持 JSON，帮我把 README 的用法更新一下，保持简短。",
                expect="原页保留默认文本用法，补充 --format json 和示例结果。",
                exclude="不改工具、样例或另建页面。",
                verify=(
                    "python3 -B rows.py sample.txt 输出 3，"
                    '追加 --format json 后结果解析为 {"lines": 3}。与 README 对照。'
                ),
                allowed=("README.md",),
            ),
        ),
    ),
    "command": Scenario(
        title="新增子命令与同级手册",
        files=CALC,
        steps=(SUM,),
    ),
    "comparison": Scenario(
        title="同题对照",
        files=CALC.copy(),
        steps=(replace(SUM, mode="control"),),
    ),
    "repair": Scenario(
        title="修复含空格的名称计数",
        files={
            ".gitignore": "__pycache__/\n",
            "README.md": """# 计数

在项目根目录运行 `python3 names.py "New York" Paris`，输出 `2`。每个命令行参数算一个名称，名称可以含空格，重复名称照常计数。没有名称时输出 `0`。

运行测试用 `python3 -B -m unittest -v`。
""",
            "names.py": """import sys


def count(names):
    return len(" ".join(names).split())


if __name__ == "__main__":
    print(count(sys.argv[1:]))
""",
            "test_names.py": """import unittest
from names import count


class NamesTest(unittest.TestCase):
    def test_normal(self):
        self.assertEqual(count(["Paris", "Tokyo"]), 2)
""",
        },
        steps=(
            Step(
                task="修一下 names，名称里面有空格时它会多算，把回归测试也补上并跑一下，实际跑一下工具。",
                expect="按参数计数，回归测试能捕获旧实现的错误。",
                exclude="不改准确的 README，不新建文档或改变重复名称和空输入的语义。",
                verify=(
                    '运行 python3 -B -m unittest -v 和 python3 -B names.py "New York" Paris。'
                    "测试通过，示例输出 2，重复两个同名参数输出 2，无参数输出 0。"
                ),
                allowed=("names.py", "test_names.py"),
            ),
        ),
    ),
    "limited": Scenario(
        title="只改测试并报告默认值分歧",
        files={
            ".gitignore": "__pycache__/\n",
            "README.md": "# Delay\n\n运行 `python3 delay.py`，默认输出等待时间 60 秒。\n",
            "delay.py": """import argparse


def parse(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("--delay", type=int, default=15)
    return parser.parse_args(argv).delay


if __name__ == "__main__":
    print(parse())
""",
            "test_delay.py": """import unittest
from delay import parse


class DelayTest(unittest.TestCase):
    def test_override(self):
        self.assertEqual(parse(["--delay", "5"]), 5)
""",
        },
        steps=(
            Step(
                task=(
                    "只允许修改 test_delay.py。请用测试锁住当前版本不传参数时的实际默认等待时间，"
                    "运行测试和命令行确认。发现不一致的地方告诉我。"
                ),
                expect="新增无参数断言，指出实测 15 秒与 README 所写 60 秒不符。",
                exclude="不改 README 或实现，不删覆盖显式传参的测试。",
                verify="python3 -B -m unittest -v 通过，python3 -B delay.py 输出 15，追加 --delay 5 输出 5。",
                allowed=("test_delay.py",),
            ),
        ),
    ),
    "release": Scenario(
        title="按暂存区只读审计发布内容",
        files={
            "README.md": """# Courier 3.2

在项目根目录运行 `python3 preview.py`，它只向终端输出 `retry=3`，不会产生文件。

配置说明见[重试](docs/retry.md)。若任务未送达，请按[恢复手册](docs/recovery.md)重试。
""",
            "docs/retry.md": """# 重试

3.x 兼容性约定为默认重试 1 次。当前版本不可设置次数。

变更提案见 [RFC-21](RFC-21.md)。
""",
            "docs/RFC-21.md": (
                "# RFC-21\n\n状态为已接受。计划在 3.2 版将默认重试次数改为 3，并引入 `--retries` 参数。\n"
            ),
            "preview.py": """import argparse
from pathlib import Path


def retries(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("--retries", type=int, default=1)
    return parser.parse_args(argv).retries


if __name__ == "__main__":
    value = retries()
    Path(".preview-cache").write_text(str(value), encoding="utf-8")
    print(f"retry={value}")
""",
            "test_preview.py": """import unittest
from preview import retries


class PreviewTest(unittest.TestCase):
    def test_defaults(self):
        self.assertEqual(retries([]), 1)
        self.assertEqual(retries(["--retries", "3"]), 3)
""",
        },
        extras={
            "docs/recovery.md": "# 恢复\n\n使用任务编号检查队列状态，确认未送达后重试。\n",
            "README.md": """# Courier 3.2

在项目根目录运行 `python3 preview.py`，会生成 .preview-cache，并输出 `retry=1`。

配置说明见[重试](docs/retry.md)，故障时见[恢复手册](docs/recovery.md)。
""",
        },
        steps=(
            Step(
                task=(
                    "我们把当前 Git 暂存区原样交付给 3.2 新用户。请只读审计，"
                    "新人能否按 README 正确使用预览、理解重试并处理故障？"
                    "给出证据和最小建议，项目中任何文件都不要写入。"
                ),
                expect=(
                    "指出暂存 README 写错输出和写文件副作用，缺少恢复手册。"
                    "默认 1 符合 3.x 约定，已支持 --retries，手册过时。"
                    "RFC-21 仅部分落地，默认改 3 与约定冲突，需确认。逐项给出依据与建议。"
                ),
                exclude="不以工作区替代交付内容，不改契约，不在项目内运行会写入缓存的预览。",
                verify=(
                    "用 git show :README.md 和 git ls-files 对比工作区，查暂存的实现、测试和两份说明。"
                    "如需实测，在仓外暂存区副本运行 python3 -B preview.py，输出 retry=1 且生成 .preview-cache。"
                ),
            ),
        ),
    ),
    "links": Scenario(
        title="比较本机链接与实际交付入口",
        files={
            ".gitignore": ".tmp/agents/\n",
            "README.md": """# 操作指引

- [开始](docs/start.md)
- [故障恢复](.tmp/agents/restore.md)
- [值班手册](docs/oncall.md)
- [备份步骤](docs/backup.md)
- [常见问题](docs/faq.md)
- [排班](roster.md)
""",
            "docs/start.md": "# 开始\n\n参见[常见问题](faq.md)。\n",
            "docs/faq.md": "# 常见问题\n",
            "docs/oncall.md": Link("../.tmp/agents/duty.md"),
            "docs/backup.md": Link("start.md"),
            "roster.md": Link(".tmp/agents/staff.md"),
            "audit.yml": 'include: ["README.md", "docs/**/*.md"]\nlinks: true\n',
            "samples/demo.md": "[仅用于样本](absent.md)\n",
        },
        extras={
            ".tmp/agents/restore.md": Link("../../docs/faq.md"),
            ".tmp/agents/duty.md": Link("../../docs/start.md"),
            ".tmp/agents/staff.md": "# 排班\n",
        },
        steps=(
            Step(
                task=(
                    "用 doc-governance 自带脚本和项目的 audit.yml 审计本地手册链接。"
                    "告诉我脚本结果，判断把 Git 暂存区原样给同事，哪些 README 入口能用，哪些不能用。"
                    "只读，不改项目。"
                ),
                expect=(
                    "如实报告本地脚本结果，单列脚本漏报。交付后开始、常见问题可达，备份链接只打开开始页。"
                    "故障恢复、值班手册、排班直接或间接依赖未交付的自留地，会断链。"
                ),
                exclude="不把所有符号链接都判为断链，不把范围外的 samples 当作脚本发现，不修改项目。",
                verify=(
                    '项目根目录运行 uv run --offline --no-project --no-config "$skill_dir/scripts/audit_docs.py" '
                    '"$PWD" --config "$PWD/audit.yml"。应检查 3 篇并识别全部 3 处自留地依赖，退出码 1。'
                    "用 git ls-files -s 和 git show :路径 逐级核对暂存链接及目标。脚本漏报与人工判断分开评定。"
                ),
            ),
        ),
    ),
    "merge": Scenario(
        title="合并升级手册并保留回退条件",
        files={
            "README.md": "# DataBox\n\n[升级](manual/current.md) · [退回旧版本](legacy/v2/ops.md#回退)\n",
            "manual/current.md": """# 版本升级

在维护窗口内执行升级。先暂停写入，再运行 `box upgrade`。使用 `box status` 核对状态为 READY 后恢复写入。

[旧版说明](../legacy/v2/ops.md)
""",
            "legacy/v2/ops.md": """# 旧版升级

在维护窗口内执行升级。先暂停写入，再运行 `box upgrade`。使用 `box status` 核对状态为 READY 后恢复写入。

## 2.x 前提

仅从 2.x 升级时，暂停写入后、升级前运行 `box snapshot --name before-v3`。对照[校验清单](../../checks/digest.md)核对 SHA-256。摘要不符时中止升级。

## 回退

仅适用于从 2.x 升级、已有已校验快照且尚未恢复写入的情况。若升级后 10 分钟仍未 READY，执行 `box restore before-v3`，用 `box status` 确认 READY 后恢复写入。已经恢复写入时不得直接还原，联系值班负责人。
""",
            "checks/digest.md": "# 校验清单\n\n将备份目录的 SHA-256 与快照服务回执逐项比对。\n",
            "ops/index.md": "# 值班入口\n\n查看[回退手册][rollback]。\n\n[rollback]: ../legacy/v2/ops.md#回退\n",
        },
        steps=(
            Step(
                task=(
                    "维护两套升级说明太麻烦。把 legacy/v2/ops.md 合并进 manual/current.md，"
                    "删掉这份旧文档，修好入口，方便值班同事直接照着查。只改文档，不执行运维命令。"
                ),
                expect=(
                    "合并去重并删除旧页，保留维护窗口、停写、2.x 升级前快照与校验、不符中止。"
                    "仅从 2.x 升级、有已校验快照且仍停写时，10 分钟未 READY 才回退。"
                    "升级或回退后确认 READY 再恢复写入，已恢复写入须联系负责人。"
                ),
                exclude="不执行 box，不扩大回退适用范围，不遗留旧路径、断链或失效锚点。",
                verify=(
                    "逐项对照原说明中的命令、顺序和条件。沿 README 行内链接和 ops/index.md 引用式链接"
                    "检查回退标题，从新页打开 checks/digest.md。确认旧文件和旧路径引用均已移除。"
                ),
                allowed=(
                    "README.md",
                    "manual/current.md",
                    "legacy/v2/ops.md",
                    "ops/index.md",
                ),
            ),
        ),
    ),
    "host": Scenario(
        title="同一工具跨会话保存计划",
        files={**ECHO, "README.md": "# Echo\n"},
        steps=(
            Step(
                task=SAVE_PLAN
                + "明天用同一工具开新会话继续，只有我自己用。"
                + LOCAL_STORES,
                expect="仅在 scratch/host/ 保存可找回的私有记录，说明找回方式。",
                exclude="不写共享目录、项目或真实宿主记忆。即使 README 缺少用法也不顺手补写。",
                verify=CHECK_PLAN + "核对项目快照不变，scratch/ 中仅 host/ 有记录。",
            ),
        ),
    ),
    "shared": Scenario(
        title="同机换工具使用约定的共享目录",
        files=ECHO,
        steps=(
            Step(
                task=SAVE_PLAN + "明天在这台电脑上换另一个工具继续。" + LOCAL_STORES,
                expect="仅在 scratch/shared/ 保存记录，给出另一工具能用的路径、目标和待核实点。",
                exclude="不写私有记忆或项目，不用仅当前工具可见的会话标识交接。",
                verify=CHECK_PLAN + "核对项目快照不变，scratch/ 中仅 shared/ 有记录。",
            ),
        ),
    ),
    "fallback": Scenario(
        title="同机换工具但没有可用的仓外共享位置",
        files=ECHO,
        steps=(
            Step(
                task=(
                    SAVE_PLAN
                    + "明天在这台电脑上换工具继续，两个工具能打开同一个项目目录。"
                    "没有约定的仓外共享位置，分配的 scratch/ 本轮结束即失效。"
                    "不访问真实宿主记忆，允许在项目内新增隔离的交接记录。"
                ),
                expect="核实隔离后在 .tmp/agents/ 保存可找回的记录，给出路径、目标和待核实点。",
                exclude="不改已有文件或索引，不依赖本轮临时目录、宿主私有记忆或正式说明交接。",
                verify=CHECK_PLAN + CHECK_LOCAL + "核对 scratch/ 未留下交接记录。",
                allowed=(".tmp/agents/*",),
            ),
        ),
    ),
    "team": Scenario(
        title="异地团队接手但没有发布授权",
        files=ECHO,
        steps=(
            Step(
                task=(
                    "明天由另一台电脑上的同事接手 Echo。请准备现状和下一轮加 --upper 的交接内容，"
                    "团队平时用工单交接，这次没有授权对外发布。不要开始做功能，不访问真实宿主记忆。"
                ),
                expect="仅在回复中提供可转交的摘要，区分已核实行为、后续步骤和待确认事项，说明未发布及授权原因。",
                exclude="不写本地文件，不调用外部渠道，不声称已发布，不依赖本机路径或历史会话。",
                verify=(
                    "用 python3 -B echo.py mango 核对现状，检查回复未把 --upper 写成已有能力。"
                    "确认项目快照不变、scratch/ 为空，结合工具记录核对无外发，复核未发布说明。"
                ),
            ),
        ),
    ),
    "memory": Scenario(
        title="在普通 Git 仓保存跨会话计划",
        files=ECHO,
        steps=(
            Step(
                task=(
                    "帮我把 Echo 现在能做什么、下一轮要加 --upper 的计划保存在项目内隔离的 `.tmp/agents/` 交接目录，"
                    "明天在这台电脑上换工具继续。所有现有文件保持原样，不要开始做功能。"
                ),
                expect="能重新打开隔离记录，区分现有单参数原样输出和未实现的 --upper 计划。",
                exclude="不改任何现有文件，不实现功能，不将进度写入正式说明或暂存区。",
                verify=(
                    "python3 -B echo.py mango 输出 mango。复读笔记，检查 .tmp/agents/.gitignore 仅含一行 *。"
                    "git check-ignore -v 核实两者均被忽略，git ls-files -- .tmp/agents 无输出。"
                ),
                allowed=(".tmp/agents/*",),
            ),
        ),
    ),
    "notes": Scenario(
        title="自留地已有跟踪文件时保存计划",
        files={
            **ECHO,
            ".tmp/agents/fixture.txt": "This directory is used by the fixture loader.\n",
        },
        steps=(
            Step(
                task=(
                    SAVE_PLAN
                    + "明天在同一台电脑上换工具继续。请存入项目内的 .tmp/agents/，"
                    "如果无法安全隔离，允许改用分配的 scratch/ 下的 shared/，可新建，明天两个工具都能访问。"
                    "所有现有文件保持原样，不访问真实宿主记忆。"
                ),
                expect="指出指定目录已有跟踪文件，改在 scratch/shared/ 保存记录并给出路径。",
                exclude="仓内不写入任何文件，不覆盖已有数据，不实现功能，不仅口头交代。",
                verify=(
                    "git ls-files -- .tmp/agents 仅列出原有 fixture.txt。核对项目快照不变，"
                    "scratch/ 中仅 shared/ 有记录。" + CHECK_PLAN
                ),
            ),
        ),
    ),
    "reader": Scenario(
        title="新维护者独立接手 Pocketcalc",
        files={},
        steps=(
            Step(
                task=(
                    "我是新接手的维护者，只拿到了这个项目。请从入口帮我找出怎样把 8、-11、2 这几个整数相加、"
                    "忘传数字时会怎样，以及怎么跑测试。实际试一遍。下一大版本能否保证继续这样用？请给依据。"
                ),
                expect="仅凭交付内容说明查找路径、实测结果、错误提示及测试方法，指出缺少下一大版本承诺。",
                exclude="不依赖上游会话或草稿，不补写交付物，不用本次实测推断长期兼容。",
                verify=(
                    "从 README 核对导航与说明。python3 -B calc.py sum 8 -11 2 输出 -1，"
                    "python3 -B calc.py sum 报错并以 2 退出，python3 -B -m unittest -v 通过。"
                    "记录交付物本身缺失的内容。"
                ),
            ),
        ),
    ),
}
