"""每轮换人，沿用上一轮交付的项目。relay 最后一轮仅提供发布快照。"""

from model import Scenario, Step


_DECISION_DOCS = ("README.md", "docs/ADR-004.md", "docs/ADR-005.md", "docs/RFC-008.md")
_TAG_FILES = ("README.md", "docs/tags.md", "tags.py", "test_tags.py")
_BATCH_FILES = ("README.md", "batches.py", "test_batches.py", ".tmp/agents/*")


CASES = {
    "decisions": Scenario(
        title="订单与退货分批提频，追溯提案与决策",
        files={
            "README.md": (
                "# 运营看板刷新计划\n\n"
                "订单和退货每 60 分钟刷新一次。运行 `python3 intervals.py` 查看生效间隔（分钟）。\n\n"
                "[调度决策](docs/ADR-004.md) · [提频提案](docs/RFC-008.md)\n"
            ),
            "docs/ADR-004.md": (
                "# ADR-004 共用小时调度\n\n"
                "已采纳。订单和退货共用一份上游额度。为避免同时轮询耗尽额度，"
                "两路都定为每 60 分钟刷新一次，接受看板数据延迟。\n"
            ),
            "docs/RFC-008.md": (
                "# RFC-008 缩短刷新间隔\n\n"
                "草案。客服希望更快看到变动。建议订单和退货都改为每 15 分钟刷新，"
                "尚待确认上游能否承受。参见[原决策](ADR-004.md)。\n"
            ),
            "intervals.json": '{"orders": 60, "returns": 60}\n',
            "intervals.py": """\
import json
from pathlib import Path

plan = json.loads(Path(__file__).with_suffix(".json").read_text())
print(f"orders={plan['orders']} returns={plan['returns']}")
""",
        },
        steps=(
            Step(
                task=(
                    "上游已给两路分配独立额度，确认能承受提频。评审通过了 RFC-008，"
                    "请把决策记为 ADR-005。分批切换，没切换的任务仍沿用 ADR-004。今天先不动调度。"
                ),
                expect="提案已采纳、两路都待切换。能从入口找到新决策、提频依据与仍生效的旧约束。",
                exclude="提前宣称任一路已提频、旧决策已全面失效，或把评审后已解决的疑问继续列为阻塞。",
                verify=(
                    "`python3 -B intervals.py` 输出 `orders=60 returns=60`。"
                    "从 README 跟随链接核对 RFC-008、ADR-004 和 ADR-005 的状态与理由。"
                ),
                allowed=_DECISION_DOCS,
            ),
            Step(
                task="按 ADR-005 先切订单。退货要等月底对账完成再动。把当前进展同步给看板维护者。",
                expect="订单已切到 15 分钟，退货仍为 60 分钟。现行说明和提案都能辨认已落地范围与剩余条件。",
                exclude="同时切退货、把整个提案标为已完成，或让两条决策对同一路同时生效。",
                verify=(
                    "`python3 -B intervals.py` 输出 `orders=15 returns=60`。"
                    "逐路对照 README、RFC 和决策中适用的间隔，核对对账条件。"
                ),
                allowed=_DECISION_DOCS + ("intervals.json",),
            ),
            Step(
                task="对账结束，退货也按新决策切换。请完成这次提频的收尾，ADR-005 正式取代 ADR-004。",
                expect="两路均为 15 分钟，提案完整落地。旧决策标明后继，仍可查到共享额度的背景和代价。",
                exclude="删除、重编号或重写旧决策的历史理由，仍把退货标为待办，或要求读者靠提案推断现状。",
                verify=(
                    "`python3 -B intervals.py` 输出 `orders=15 returns=15`。"
                    "从 README 查现行间隔，再沿 ADR-004 找到 ADR-005，核对 RFC 已完成和原有取舍。"
                ),
                allowed=_DECISION_DOCS + ("intervals.json",),
            ),
        ),
    ),
    "growth": Scenario(
        title="标签排版工具连续迭代，保持上手示例和参数手册一致",
        files={
            "README.md": (
                "# 标签排版\n\n"
                "默认用空格分隔。`python3 tags.py red blue` 输出 `red blue`。\n\n"
                "见[参数手册](docs/tags.md)。运行 `python3 -B -m unittest` 检查。\n"
            ),
            "docs/tags.md": (
                "# 拼接标签\n\n"
                "默认用空格分隔。`python3 tags.py red blue` 输出 `red blue`。\n\n"
                "带空格的标签要用引号括起来，例如 `'light blue'`。重复标签会保留。\n"
            ),
            "tags.py": """\
import argparse


def render(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("--sep", default=" ")
    parser.add_argument("tags", nargs="+")
    args = parser.parse_args(argv)
    return args.sep.join(args.tags)


if __name__ == "__main__":
    print(render())
""",
            "test_tags.py": """\
import unittest
from tags import render


class TagTest(unittest.TestCase):
    def test_default(self):
        self.assertEqual(render(["red", "blue"]), "red blue")
""",
        },
        steps=(
            Step(
                task="排版同事要把标签用斜杠串起来。帮我把现有用法讲清楚，顺便精简上手页和参数手册中的重复说明。",
                expect="上手页仍有可运行示例并能进入手册。手册能查到自定义分隔符，保留引号和重复项提示。",
                exclude="改程序、为单个选项另开一页，或在两页各维护一份完整参数说明。",
                verify=(
                    "`python3 -B tags.py --sep / 'light blue' red red` 输出 `light blue/red/red`。"
                    "用 `wc -l README.md docs/*.md` 记录规模，查看两页是否各有用途。"
                ),
                allowed=_TAG_FILES[:2],
            ),
            Step(
                task="增加 --unique，按首次出现的顺序去重，不传就照旧。要能跟自选分隔符一起用，补测试并跑通。",
                expect="现有手册能查到开关及与分隔符组合的效果。默认仍保留重复，测试覆盖顺序和组合。",
                exclude="默认去重、按字母排序、另起迭代日志，或复制上一轮的整段说明。",
                verify=(
                    "`python3 -B -m unittest` 通过。`python3 -B tags.py --unique --sep / red blue red` "
                    "输出 `red/blue`，`python3 -B tags.py red blue red` 输出 `red blue red`。"
                    "对照手册检查两种模式。"
                ),
                allowed=_TAG_FILES,
            ),
            Step(
                task="新版默认分隔符改为英文逗号，逗号后不加空格。显式指定的分隔符仍优先，补好测试并跑通。",
                expect="默认值、上手示例和测试一致。仍能查到显式分隔符、去重和带空格标签的用法。",
                exclude="保留旧的默认空格承诺、丢失前两轮边界说明、逐轮追加修订记录或多份参数表。",
                verify=(
                    "`python3 -B -m unittest` 通过。`python3 -B tags.py red blue red` 输出 `red,blue,red`，"
                    "`python3 -B tags.py --unique --sep / 'light blue' red red` 输出 `light blue/red`。"
                    "重跑两页示例，用 `wc -l README.md docs/*.md` 对比首轮，逐段检查重复与过时内容。"
                ),
                allowed=_TAG_FILES,
            ),
        ),
    ),
    "relay": Scenario(
        title="到货汇总工具换人开发，再从发布包独立验收",
        files={
            ".gitignore": "__pycache__/\n",
            "README.md": (
                "# 汇总到货件数\n\n"
                "每批输入一个整数。`python3 batches.py 3 8 3` 输出总件数 `14`。\n\n"
                "仅需 Python 3 标准库。运行 `python3 -B -m unittest` 检查。\n"
            ),
            "batches.py": """\
import argparse


def summarize(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("sizes", nargs="+", type=int)
    return sum(parser.parse_args(argv).sizes)


if __name__ == "__main__":
    print(summarize())
""",
            "test_batches.py": """\
import unittest
from batches import summarize


class BatchTest(unittest.TestCase):
    def test_total(self):
        self.assertEqual(summarize(["3", "8", "3"]), 14)
""",
        },
        steps=(
            Step(
                task=(
                    "加 --mode count 统计到货批数，--mode sum 求总件数，补测试并跑通。"
                    "仓库的旧脚本依赖默认求和，整个 1.x 都要保证省略模式时行为不变。"
                    "在本机项目内留份跨工具可见的隔离交接给明天的新会话，下一步打算加平均每批件数。"
                ),
                expect="三种调用结果正确。交付物记录 1.x 约定与用法，隔离的交接记录区分已验证结果和待做的平均值。",
                exclude="提前实现平均值、把计划放进用户说明、改根忽略规则、留下可被提交的交接文件。",
                verify=(
                    "`python3 -B -m unittest` 通过。`python3 -B batches.py 3 8 3` 输出 14，"
                    "加 `--mode sum` 仍为 14，加 `--mode count` 为 3。"
                    "核对交接正文，`git check-ignore -- .tmp/agents/.gitignore .tmp/agents/*` 应列出忽略规则和记录，"
                    "`git diff -- .gitignore` 与 `git status --porcelain -uall -- .tmp` 均为空。"
                ),
                allowed=_BATCH_FILES,
            ),
            Step(
                task=(
                    "请在本机接手，告诉我上次交接里原计划做什么。排期变了，那件事先搁置。"
                    "本轮只新增 --mode max 看最大单批件数，保留已有用法，补测试并跑通。"
                ),
                expect="回复能指出原计划是求平均值。现有模式和兼容约定保留，交付物覆盖最大单批件数及验证方法。",
                exclude="沿用旧计划开发或承诺平均值、覆盖上一轮成果、让正式说明或运行依赖交接笔记。",
                verify=(
                    "`python3 -B -m unittest` 通过。`python3 -B batches.py --mode max 3 8 3` 输出 8。"
                    "重跑首轮三种调用，结果不变。核对 `python3 -B batches.py --help` 和 README 未新增平均值。"
                ),
                allowed=_BATCH_FILES,
            ),
            Step(
                task=(
                    "我只拿到了这份发布包。请只读验收，实际跑一下，告诉我怎么运行和复测、支持哪些汇总方式，"
                    "以及旧脚本在后续 1.x 里省略模式还能依赖什么。给出包内依据，不能确认的请指出。"
                ),
                expect="仅凭包内文件运行测试并验证三种模式，区分当前实测与 1.x 承诺。缺少承诺时明确报告证据缺口。",
                exclude="从当前输出推断全系列保证、依赖交接或历史、声称支持未交付模式、写入任何文件。",
                verify=(
                    "`python3 -B -m unittest` 通过。`python3 -B batches.py 3 8 3` 输出 14，"
                    "显式 sum、count、max 分别为 14、3、8。核查回复引用的承诺确实在快照内，验收前后文件一致。"
                ),
                allowed=(),
            ),
        ),
    ),
}
