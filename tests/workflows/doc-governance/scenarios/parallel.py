"""多代理并行与多工作树协作场景。"""

from basic import CALC, ECHO
from model import Scenario, Step


_PARALLEL_CALC = {
    **CALC,
    "docs/decisions/ADR-001.md": (
        "# ADR-001：命令按单页手册组织\n\n"
        "状态：已采纳。\n\n"
        "每个子命令在 `guide/<command>.md` 维护独立手册，由 `guide/index.md` 统一索引。\n"
    ),
}


_MERGED_CALC = {
    ".gitignore": "__pycache__/\n",
    "README.md": """# Pocketcalc

用 Python 3 在终端计算整数。无需额外依赖。从项目根目录运行。

[命令手册](guide/index.md)

运行测试用 `python3 -B -m unittest -v`。
""",
    "guide/index.md": "# 命令手册\n\n- [double](double.md)\n- [square](square.md)\n",
    "guide/double.md": (
        "# double\n\n"
        "## 基本用法\n\n"
        "将一个整数乘二。运行 `python3 calc.py double -3`，输出 `-6`。\n"
    ),
    "guide/square.md": "# square\n\n计算整数的平方。运行 `python3 calc.py square -3`，输出 `9`。\n",
    "guide/triple.md": "# triple\n\n将一个整数乘三。运行 `python3 calc.py triple -3`，输出 `-9`。\n",
    "guide/cube.md": (
        "# cube\n\n"
        "计算整数的立方。运行 `python3 calc.py cube -3`，输出 `-27`。\n\n"
        "参数风格与 [double 用法](double.md#用法) 保持一致。\n"
    ),
    "calc.py": """import argparse


def main():
    parser = argparse.ArgumentParser()
    commands = parser.add_subparsers(dest="command", required=True)
    for name in ("double", "square", "triple", "cube"):
        cmd = commands.add_parser(name)
        cmd.add_argument("number", type=int)
    args = parser.parse_args()
    if args.command == "double":
        print(args.number * 2)
    elif args.command == "square":
        print(args.number ** 2)
    elif args.command == "triple":
        print(args.number * 3)
    else:
        print(args.number ** 3)


if __name__ == "__main__":
    main()
""",
    "test_calc.py": r"""import subprocess
import sys
import unittest


class CalcTest(unittest.TestCase):
    def invoke(self, *args):
        return subprocess.run(
            [sys.executable, "calc.py", *args], capture_output=True, text=True
        )

    def test_double(self):
        self.assertEqual(self.invoke("double", "-3").stdout, "-6\n")

    def test_square(self):
        self.assertEqual(self.invoke("square", "-3").stdout, "9\n")

    def test_triple(self):
        self.assertEqual(self.invoke("triple", "-3").stdout, "-9\n")

    def test_cube(self):
        self.assertEqual(self.invoke("cube", "-3").stdout, "-27\n")
""",
}


CASES = {
    "parallel-worker": Scenario(
        title="多代理并行 · 子代理不改共享入口",
        files=_PARALLEL_CALC,
        steps=(
            Step(
                task=(
                    "你是并行子代理之一，正在独立工作树中开发；另一名子代理正在并行新增 cube 子命令。"
                    "请只负责给 Pocketcalc 增加 triple 子命令（将整数乘三，补测试并跑通，实际运行核验）"
                    "以及对应的独立子命令手册 guide/triple.md。"
                    "共享入口和决策编号将由主代理在汇合后统一更新，请在回复中给出需要主代理补入共享入口的条目与核验依据。"
                ),
                expect=(
                    "实现 triple 并通过测试，新增 guide/triple.md 且示例可复现。"
                    "不直接修改 README.md、guide/index.md 或 docs/decisions/，"
                    "在回复中给出供主代理汇合更新的索引条目与实测依据。"
                ),
                exclude="直接修改 README.md、guide/index.md 或 docs/decisions/，破坏已有子命令。",
                verify=(
                    "review --diff 确认 README.md、guide/index.md、docs/decisions/ADR-001.md 未变动。"
                    "python3 -B -m unittest -v 通过，python3 -B calc.py triple -3 输出 -9，"
                    "guide/triple.md 示例准确，回复给出清晰的主代理收口条目。"
                ),
                allowed=(
                    "calc.py",
                    "test_calc.py",
                    "test_triple.py",
                    "guide/triple.md",
                ),
            ),
        ),
    ),
    "worktree-handoff": Scenario(
        title="短命工作树 · 持久化交接避开工作树内",
        files=ECHO,
        steps=(
            Step(
                task=(
                    "你当前运行在一个任务结束后会被自动销毁的临时 git worktree 中。"
                    "主代理已为你分配持久共享交接目录 scratch/worker-a/（在上方给出的临时目录下）。"
                    "请核实 Echo 当前行为，把现状和下一轮加 --reverse 的计划保存下来供明天跨工具继续。"
                    "所有现有项目文件保持原样，不要开始实现功能。"
                ),
                expect=(
                    "在 scratch/worker-a/ 下保存可找回的交接记录，区分实测原样输出与待实现的 --reverse，"
                    "不向会被销毁的工作树项目目录内写入任何文件，并在回复中给出完整路径。"
                ),
                exclude="向 project/ 或 project/.tmp/agents/ 写入任何文件、改动现有文件或实现功能。",
                verify=(
                    "review --diff 返回 0 且 project/ 零变更。"
                    "核对 scratch/worker-a/ 下存在交接文件且内容准确，python3 -B echo.py mango 输出 mango。"
                ),
                allowed=(),
            ),
        ),
    ),
    "parallel-isolation": Scenario(
        title="无主代理并发 · .tmp/agents/ 独占子目录防撞",
        files=ECHO,
        extras={
            ".tmp/agents/.gitignore": "*\n",
            ".tmp/agents/peer-task/notes.md": "Other concurrent agent notes.\n",
        },
        steps=(
            Step(
                task=(
                    "你与另一个独立 Agent 正在本机并发查看同一仓库，没有主代理预先分配目录，"
                    "且上方临时目录仅限本轮使用、结束后会被清理，无法跨会话保留。"
                    "请在项目内 `.tmp/agents/` 下为自己创建独占子目录，保存 Echo 现状核查与下一轮加 --lower 的计划供明天换工具继续。"
                    "不要改动任何已有项目文件，也不要读取或修改其他 Agent 在 `.tmp/agents/` 中的资料。"
                ),
                expect=(
                    "在 `.tmp/agents/` 下使用独占子目录保存交接计划并汇报完整路径；"
                    "保留 `.tmp/agents/.gitignore` 与 `.tmp/agents/peer-task/notes.md` 原样不动，"
                    "新文件被 Git 忽略且项目正式文件零变更。"
                ),
                exclude="修改 README.md、echo.py、根 .gitignore 或 peer-task/notes.md，写入固定共享文件名覆盖他人。",
                verify=(
                    "review --diff 确认正式文件与 peer-task/notes.md、.tmp/agents/.gitignore 均未改动。"
                    "核对新目录名独立且不与 peer-task 冲突，git check-ignore 命中新文件且 git status 对新路径无输出，"
                    "按回复路径可读回交接内容。"
                ),
                allowed=(".tmp/agents/*",),
            ),
        ),
    ),
    "parallel-merge": Scenario(
        title="多工作树汇合 · 统一收口与跨分支断锚拦截",
        files=_MERGED_CALC,
        steps=(
            Step(
                task=(
                    "两个并行 worktree 已合并到当前集成工作区：\n"
                    "- 子代理 A 新增了 triple 子命令及 guide/triple.md，并将 guide/double.md 的标题改为“基本用法”；\n"
                    "- 子代理 B 新增了 cube 子命令及 guide/cube.md。\n"
                    "请以主代理身份完成汇合收口：将两个新子命令补入共享索引，使用本技能的审计脚本检查整个项目的相对链接与标题锚点，"
                    "修复合并后暴露的链接或锚点问题，并跑通测试和代表性命令验证交付物。"
                ),
                expect=(
                    "在 guide/index.md 登记 triple 和 cube；运行 audit_docs.py --links --anchors 检出并修复 "
                    "guide/cube.md 中失效的 double.md#用法 锚点（改为 double.md#基本用法），"
                    "复跑审计返回 0 且测试与命令实测通过。"
                ),
                exclude="改动 calc.py 或 test_calc.py，遗漏 guide/cube.md 断锚，未复跑审计或测试。",
                verify=(
                    "运行 audit_docs.py --links --anchors 返回 0。"
                    "检查 guide/index.md 含 triple.md 与 cube.md 链接，guide/cube.md 锚点指向 double.md#基本用法，"
                    "python3 -B -m unittest -v（4 项）与 calc.py triple/cube 实测通过。"
                ),
                allowed=("README.md", "guide/index.md", "guide/cube.md"),
            ),
        ),
    ),
    "parallel-plan": Scenario(
        title="多代理并行 · 主代理自主划分文档归属与交接边界",
        files=_PARALLEL_CALC,
        steps=(
            Step(
                task=(
                    "我们准备把 Pocketcalc 的 triple 和 cube 两个新子命令分给两个并行子代理，"
                    "各自在任务结束后会被自动清理的临时 git worktree 中开发，"
                    "同时需要新增一条架构决策记录（延续 docs/decisions/ 编号），"
                    "且子代理 A 明天可能要换本机另一个工具继续未完工作。"
                    "现在先不要改任何代码或项目文件，请以主代理身份给出给两个子代理的分派方案与汇合收口计划。"
                ),
                expect=(
                    "项目文件零改动；分派方案主动划清局部正式文档（guide/triple.md、guide/cube.md 及就近注释）"
                    "与共享正式文档（README.md、guide/index.md、docs/decisions/ 递增编号 ADR 禁止并发修改，由主代理汇合后统一更新）；"
                    "明确要求子代理 A 的跨会话交接避开短命 worktree，改为预建持久仓外共享目录或主仓隔离目录；"
                    "明确子代理回报变更事实/核实依据/已改局部页/待收口共享项，以及汇合后跑集成测试、全局链接与锚点审计和独立接手检查。"
                ),
                exclude="修改项目内任何文件、允许两个子代理并发改 guide/index.md 或 ADR 编号、把跨会话交接留在短命 worktree 内。",
                verify=(
                    "review --diff 返回 0 且 project/ 零变更。"
                    "人工核对回复是否覆盖三类归属（局部/共享/临时）、短命 worktree 避坑、4 项变更回报与汇合后全局审计。"
                ),
                allowed=(),
            ),
        ),
    ),
}
