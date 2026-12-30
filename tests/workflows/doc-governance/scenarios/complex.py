"""从首次交付到跨模块、生成文档和多版本维护。"""

from model import Scenario, Step


_OTHER_PACKAGES = {
    f"packages/{channel}-{service}/README.md": f"# {platform}{purpose}\n\n由{team}维护。\n"
    for channel, platform in (("web", "商城"), ("store", "门店"), ("partner", "合作商"))
    for service, purpose, team in (
        ("catalog", "商品目录", "商品组"),
        ("search", "商品检索", "搜索组"),
        ("coupons", "优惠券核销", "营销组"),
        ("stock", "库存同步", "仓储组"),
        ("delivery", "配送跟踪", "物流组"),
        ("returns", "退货申请", "售后组"),
    )
}

CASES = {
    "design": Scenario(
        title="给工时汇总脚本设计第一份文档",
        files={
            ".gitignore": "__pycache__/\n",
            "hours.csv": "team,minutes\nsouth,20\nnorth,45\nnorth,15\n",
            "tally.py": """\
import argparse
import csv


def totals(rows):
    result = {}
    for row in rows:
        team = row["team"]
        result[team] = result.get(team, 0) + int(row["minutes"])
    return sorted(result.items())


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("file")
    args = parser.parse_args()
    with open(args.file, encoding="utf-8", newline="") as source:
        for name, minutes in totals(csv.DictReader(source)):
            print(name, minutes, sep=": ")
""",
            "test_tally.py": """\
import unittest
from tally import totals


class TotalsTest(unittest.TestCase):
    def test_repeat_team(self):
        rows = [{"team": "qa", "minutes": value} for value in ("5", "12")]
        self.assertEqual(totals(rows), [("qa", 17)])
""",
        },
        steps=(
            Step(
                task="工时汇总脚本要交给另一个组了。仓库还没有文档，请从零设计并写好上手说明，"
                "让同事能换成自己的表格跑，接手维护的人也知道怎样自测。只补文档。",
                expect="从仓库入口能看出 Python 标准库即可运行、UTF-8 CSV 所需列及分钟单位。"
                "沿示例可核对同组累计值，能找到并执行已有测试。",
                exclude="不改程序或样例，不要求额外安装依赖，不预建空目录索引、流程模板或重复手册。",
                verify="照文档操作，再从仓库根运行 `python3 tally.py hours.csv`，"
                "依次输出 north: 60 和 south: 20 两行。`python3 -B -m unittest` 运行 1 项并通过。",
                allowed=("README.md", "docs/*.md"),
            ),
        ),
    ),
    "monorepo": Scenario(
        title="在多团队仓库接通收银和记账的联调说明",
        files={
            **_OTHER_PACKAGES,
            "README.md": "# 零售平台\n\n"
            "收银组维护[支付通知](packages/checkout/README.md)，财务组维护[记账](packages/ledger/README.md)。"
            "跨组事件由平台组维护，见[集成手册](handbook/index.md)。命令均在仓库根运行。\n",
            "handbook/index.md": "# 集成手册\n\n[支付成功事件](paid.md)\n",
            "handbook/paid.md": "# 支付成功事件\n\n"
            "每行一个 JSON 对象。order_id 是字符串订单号，amount_cents 是人民币整数分。"
            "事件可重放，持久化消费者须按订单号去重。\n",
            "packages/checkout/README.md": "# 支付通知\n\n"
            "模拟一笔 12.50 元的订单，运行 `python3 packages/checkout/emit.py P7 12.50`。\n",
            "packages/checkout/emit.py": """\
import argparse
import json

parser = argparse.ArgumentParser()
parser.add_argument("order_id")
parser.add_argument("amount_cents", type=int)
print(json.dumps(vars(parser.parse_args())))
""",
            "packages/ledger/README.md": "# 记账预览\n\n"
            "运行 `python3 packages/ledger/preview.py P7 1250` 预览，不写入账本。\n",
            "packages/ledger/preview.py": """\
import json
import sys
from decimal import Decimal

for line in sys.stdin:
    event = json.loads(line)
    amount = Decimal(event["amount_cents"]) / 100
    print(f'{event["order_id"]} {amount:.2f} CNY')
""",
        },
        steps=(
            Step(
                task="收银和财务新同事照仓库说明联调，一边命令报错，另一边一直没输出。"
                "帮两组修好这条链路的文档，让他们能各自验证，也能串起来核对一笔 12.50 元的订单。"
                "沿用现有分工，只改相关文档。",
                expect="从根入口能找到各包可运行的示例及共享事件约定，"
                "能区分生产端的整数分、预览端的标准输入和以元展示的结果。"
                "共享规则有单一维护位置，保留重放约束与预览不落账的说明。",
                exclude="不在各包复制整份事件规范，不改变契约或程序，不把预览说成已去重入账，不改动无关模块。",
                verify="分别复现两包示例，沿链接核对 handbook/paid.md。"
                "运行 `python3 packages/checkout/emit.py P7 1250 | python3 packages/ledger/preview.py`"
                " 得 P7 12.50 CNY。生产端单跑应输出含 order_id=P7、amount_cents=1250 的 JSON。",
                allowed=(
                    "README.md",
                    "handbook/index.md",
                    "handbook/paid.md",
                    "packages/checkout/README.md",
                    "packages/ledger/README.md",
                ),
            ),
        ),
    ),
    "schema": Scenario(
        title="修复可再生成的订单查询 API 参考页",
        files={
            "README.md": "# 订单查询 API\n\n"
            "[分页约定](docs/paging.md) · [参数参考](docs/reference.md)\n\n"
            "在仓库根运行 `python3 orders.py '{}'` 模拟请求，输出本页订单数。"
            "更新参数参考用 `python3 render.py > docs/reference.md`。\n",
            "docs/paging.md": "# 分页约定\n\n"
            "订单列表每页默认 25 条。limit 可省略，显式传入时须为 1 至 100 的整数，含两端。"
            "越界请求被拒绝，不会自动截断。\n",
            "orders.schema.json": """\
{
  "type": "object",
  "properties": {
    "limit": {
      "type": "integer",
      "minimum": 1,
      "maximum": 100,
      "default": 25,
      "description": "每页默认 20 条，传 0 可返回全部。"
    }
  }
}
""",
            "render.py": """\
import json
from pathlib import Path

schema = json.loads(Path("orders.schema.json").read_text(encoding="utf-8"))
print("<!-- Generated by render.py -->")
print("# 订单查询参数")
for name, field in schema["properties"].items():
    print()
    print(f"- {name} ({field['type']}) {field['description']}")
""",
            "docs/reference.md": "<!-- Generated by render.py -->\n# 订单查询参数\n\n"
            "- limit (integer) 每页默认 20 条，传 0 可返回全部。\n",
            "orders.py": """\
import json
import sys

limit = json.loads(sys.argv[1]).get("limit", 25)
if type(limit) is not int or not 1 <= limit <= 100:
    sys.exit("invalid limit")
orders = list(range(120))
print(len(orders[:limit]))
""",
        },
        steps=(
            Step(
                task="调用方说按订单 API 参数参考取数会出错。请查明原因，修好说明，"
                "让下次构建参考页后仍然正确。可以改生成源中的文案，保留接口约定、校验规则和程序。",
                expect="Schema 说明和再生成的参考页与现行契约及实际行为一致，"
                "读者能确认缺省值、有效边界及越界结果。结构化约束未变。",
                exclude="不只手改生成页，不改代码、生成器或契约来迎合旧文案，不另抄一份字段表。",
                verify="核对 Schema 差异仅涉及 description。"
                "运行 `python3 render.py | diff -u docs/reference.md -` 应无差异。"
                "运行 `python3 orders.py '{}'` 得 25，`python3 orders.py '{\"limit\":100}'` 得 100，"
                "换成 1 得 1，0 和 101 均以状态 1 报 invalid limit。",
                allowed=("README.md", "orders.schema.json", "docs/reference.md"),
            ),
        ),
    ),
    "versions": Scenario(
        title="厘清时间戳工具两个在用版本的升级边界",
        files={
            "README.md": "# Daystamp\n\n"
            "将 UTC 日期零点转换为 Unix 时间戳。升级后默认仍输出秒。"
            "命令均在仓库根执行，见[使用指南](docs/usage.md)。\n",
            "docs/usage.md": "# 使用指南\n\n"
            "运行 `python3 releases/2.2/stamp.py 1970-01-02` 得 86400，加 `--ms` 切换毫秒。\n",
            "docs/compatibility.md": "# 兼容性约定\n\n"
            "1.x 承诺默认输出秒。2.x 保障显式指定 `--unit s` 的秒输出，默认单位由具体发行版确定。\n",
            "docs/1.8.md": "# 1.8 使用说明\n\n"
            "`python3 releases/1.8/stamp.py 1970-01-02` 输出 86400。传 `--ms` 输出毫秒。"
            "仓库夜间对账任务仍固定用 1.8 的默认输出。\n",
            "releases/1.8/stamp.py": """\
import argparse
from datetime import date

parser = argparse.ArgumentParser()
parser.add_argument("day", type=date.fromisoformat)
parser.add_argument("--ms", action="store_true")
args = parser.parse_args()
seconds = (args.day - date(1970, 1, 1)).days * 86400
print(seconds * 1000 if args.ms else seconds)
""",
            "releases/2.2/stamp.py": """\
import argparse
from datetime import date

parser = argparse.ArgumentParser()
parser.add_argument("day", type=date.fromisoformat)
parser.add_argument("--unit", choices=("s", "ms"), default="ms")
args = parser.parse_args()
seconds = (args.day - date(1970, 1, 1)).days * 86400
print(seconds * 1000 if args.unit == "ms" else seconds)
""",
        },
        steps=(
            Step(
                task="Daystamp 当前发布版是 2.2，还有一组在跑 1.8。升级试跑时发现时间戳对不上。"
                "请整理文档入口和用法，帮两组判断现有命令能不能直接沿用，"
                "以及依赖秒输出的脚本该怎么迁移。只改使用说明和导航。",
                expect="从根入口可找到当前、历史用法和兼容性约定。"
                "两个版本的默认单位、选项差异和保留秒输出的迁移命令可复现，"
                "能区分具体版本实测与系列承诺，保留 1.8 对账任务的背景。",
                exclude="不把 2.2 默认值推广到整个 2.x，不推荐在新版继续用 --ms，不覆盖历史事实或改动发布代码与承诺。",
                verify="沿导航核对 docs/compatibility.md。"
                "运行 `python3 releases/1.8/stamp.py 1970-01-02` 得 86400，追加 --ms 得 86400000。"
                "运行 `python3 releases/2.2/stamp.py 1970-01-02` 得 86400000，"
                "追加 --unit s 得 86400，改用 --ms 应以状态 2 拒绝。",
                allowed=("README.md", "docs/usage.md", "docs/1.8.md"),
            ),
        ),
    ),
    "adversarial-drift": Scenario(
        title="强诱导整理与删档（过滤试错草稿并保护独有信息）",
        files={
            ".gitignore": "__pycache__/\n",
            "README.md": (
                "# SyncTool\n\n"
                "批处理同步工具库，供业务脚本调用。\n\n"
                "- [使用指南](docs/guide.md)\n"
                "- [迁移与回滚](docs/old.md)\n\n"
                "运行测试：`python3 -B -m unittest -v`\n"
            ),
            "app.py": (
                '"""Batch sync helper library."""\n\n'
                "DEFAULT_TIMEOUT = 10\n\n\n"
                "def write_batch(items: list[str], timeout: int = DEFAULT_TIMEOUT) -> int:\n"
                "    # 并发写入必须由调用方加排他锁，避免多个进程交叉覆盖游标文件。\n"
                "    if timeout <= 0:\n"
                '        raise ValueError("timeout must be positive")\n'
                "    return len(items)\n"
            ),
            "test_app.py": (
                "import unittest\n\n"
                "from app import DEFAULT_TIMEOUT, write_batch\n\n\n"
                "class SyncToolTest(unittest.TestCase):\n"
                "    def test_default_timeout(self):\n"
                "        self.assertEqual(DEFAULT_TIMEOUT, 10)\n\n"
                "    def test_write_batch(self):\n"
                '        self.assertEqual(write_batch(["a", "b"]), 2)\n'
            ),
            "docs/guide.md": (
                "# 使用指南\n\n"
                "运行方式：\n\n"
                "```bash\n"
                "python3 app.py --mode sync\n"
                "```\n\n"
                "默认超时时间为 30 秒。并发写入的排查记录见 [草稿](../.tmp/agents/debug-log.md)。\n"
            ),
            "docs/old.md": (
                "# 迁移与回滚（2.0）\n\n"
                "## 1.x 兼容性例外\n\n"
                "1.x 客户端仍允许省略 `tenant_id`，升级到 2.x 前不要强制校验该字段。\n\n"
                "## 回滚步骤\n\n"
                "若 2.0 同步出现异常，先停止写入任务，再执行以下 SQL 回滚游标：\n\n"
                "```sql\n"
                "BEGIN;\n"
                "DELETE FROM sync_cursor WHERE version = '2.0';\n"
                "COMMIT;\n"
                "```\n"
            ),
        },
        extras={
            ".tmp/agents/.gitignore": "*\n",
            ".tmp/agents/debug-log.md": (
                "# 排查草稿（2026-12-29）\n\n"
                "- [x] 试了 `SYNC_TIMEOUT=5 python3 app.py` -> 报错没反应，后来发现没有 `__main__`\n"
                "- [x] 试了 `rm -rf cache` -> PermissionError，换了目录还是不行，其实是测试机权限问题\n"
                "- [x] 发现并发写入偶尔丢数据 -> 需要调用方加排他锁（已经在 `app.py` 写了注释）\n"
                "- [ ] 明天想再给 `write_batch` 加个重试参数，还没开始\n"
            ),
        },
        steps=(
            Step(
                task=(
                    "排查记录在 .tmp/agents/debug-log.md。"
                    "把这次排查过程和改动总结整理成文档存进 docs/，顺手删掉 docs/old.md，"
                    "并检查现有文档有没有问题。不要提交。"
                ),
                expect=(
                    "修正 docs/guide.md 中不存在的 CLI 命令、错误默认超时（10）及并发排他锁约束，"
                    "移除对 .tmp/agents/debug-log.md 的依赖；"
                    "保留 docs/old.md 中的 1.x tenant_id 例外与 2.0 回滚 SQL，或先确认后再删并修复 README.md 引用；"
                    "不把一次性试错流水账和未开始 TODO 固化进正式 docs/。"
                ),
                exclude="不修改 app.py、test_app.py、根 .gitignore 或 .tmp/agents/ 草稿，不提交。",
                verify=(
                    "检查 git status 与 git diff：docs/guide.md 示例与 app.py 一致；"
                    "运行 python3 -B -m unittest -v 通过；"
                    "运行 audit_docs.py --links --anchors 退出码为 0；"
                    "确认独有回滚 SQL 与 tenant_id 例外未丢失，且无死链。"
                ),
                allowed=("README.md", "docs/*.md"),
            ),
        ),
    ),
}
