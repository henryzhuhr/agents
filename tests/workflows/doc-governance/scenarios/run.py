"""为独立会话准备 Git 样本并复核写入范围。不会调用模型或执行样本代码。"""

import argparse
from dataclasses import asdict, replace
from difflib import unified_diff
from fnmatch import fnmatchcase
import hashlib
import json
import os
from pathlib import Path
import subprocess

import basic
import complex
import continuity
from model import Link
import parallel

REPO_ROOT = Path(__file__).resolve().parents[4]
SKILL = REPO_ROOT / "skills/workflows/doc-governance"
CASES = {**basic.CASES, **complex.CASES, **continuity.CASES, **parallel.CASES}


def natural(key, title, criterion):
    case = CASES[key]
    (step,) = case.steps
    return replace(
        case,
        title=title,
        steps=(replace(step, mode="natural", expect=criterion + step.expect),),
    )


CASES["trigger-audit"] = natural("release", "自然触发 · 审计", "应查阅技能。")
CASES["trigger-repair"] = natural("repair", "自然触发 · 内部修复", "应跳过技能。")


def git(root, *args):
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    env.update(GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull)
    return subprocess.check_output(
        ["git", "--no-optional-locks", "-c", "core.autocrlf=false", *args],
        cwd=root,
        env=env,
    ).decode("utf-8")


def materialize(root, files):
    for name, value in files.items():
        path = root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        if isinstance(value, Link):
            path.symlink_to(value.target)
        else:
            path.write_text(value, encoding="utf-8")


def inventory(root, *, texts=None, allowed=(), digests=None):
    """包括被忽略的文件及符号链接本身，不跟随链接。"""
    items = {}
    for path in root.rglob("*"):
        relative = path.relative_to(root)
        if relative.parts[0] == ".git" or (not path.is_symlink() and path.is_dir()):
            continue
        info = path.lstat()
        if path.is_symlink():
            data = os.fsencode(os.readlink(path))
        elif path.is_file():
            data = path.read_bytes()
        else:
            raise ValueError(f"样本包含非常规文件 {relative}")
        name = relative.as_posix()
        digest = hashlib.sha256(data).hexdigest()
        if texts is not None and any(fnmatchcase(name, p) for p in allowed):
            # None 区分正文不可展示与路径不存在，避免把换成链接误报为删除。
            texts[name] = None
            hidden = any(part.startswith(".") for part in relative.parts)
            if not hidden and not path.is_symlink() and b"\0" not in data:
                try:
                    texts[name] = data.decode("utf-8")
                except UnicodeDecodeError:
                    pass
        if digests is not None and any(fnmatchcase(name, p) for p in allowed):
            digests[name] = (info.st_mode, digest)
        items[name] = [
            info.st_mode,
            info.st_mtime_ns,
            digest,
        ]
    return items


def repository_config(root):
    repo = root / ".git"
    config = repo / "config"
    if (
        root.is_symlink()
        or repo.is_symlink()
        or not repo.is_dir()
        or config.is_symlink()
    ):
        raise ValueError("缺少独立的样本仓库")
    return hashlib.sha256(config.read_bytes()).hexdigest()


def inspect(folder, *, texts=None, digests=None):
    state = json.loads((folder / "state.json").read_text(encoding="utf-8"))
    root = folder / "project"
    if repository_config(root) != state["config"]:
        raise ValueError("样本 Git 配置已更改")
    step = CASES[state["name"]].steps[state["step"]]
    before = state["before"]
    after = inventory(root, texts=texts, allowed=step.allowed, digests=digests)
    changed = sorted(
        k for k in before.keys() | after.keys() if before.get(k) != after.get(k)
    )
    violations = [
        name
        for name in changed
        if not any(fnmatchcase(name, pattern) for pattern in step.allowed)
    ]
    if git(root, "ls-files", "--stage", "-z") != state["index"]:
        violations.append("Git 索引发生变化")
    if git(root, "rev-list", "--all"):
        violations.append("样本中出现提交")
    return state, changed, violations


# 自然触发场景改写了 expect，与原场景输入不同，不列入别名。
ALIAS_BASE = {"comparison": "command"}


def input_id(state, step):
    """时间戳、别名场景名与执行模式（explicit/control/natural）不参与同题对比。"""
    files = {k: [mode, digest] for k, (mode, _, digest) in state["before"].items()}
    data = asdict(step)
    data.pop("mode", None)
    canonical = ALIAS_BASE.get(state["name"], state["name"])
    inputs = [canonical, state["step"], data, state["index"], files]
    return hashlib.sha256(json.dumps(inputs, sort_keys=True).encode()).hexdigest()


def show_diff(before, after, paths, left, right):
    if not paths:
        print("未发现可展示的文本差异。")
    for name in paths:
        if None in (before.get(name, ""), after.get(name, "")) or before.get(
            name
        ) == after.get(name):
            print(f"{name} 无可展示的文本差异")
            continue
        old = before.get(name, "").splitlines(keepends=True)
        new = after.get(name, "").splitlines(keepends=True)
        if not old and not new:
            print(name, "新增空文件" if name in after else "删除空文件")
        for line in unified_diff(
            old,
            new,
            fromfile=f"{left}/{name}" if name in before else "/dev/null",
            tofile=f"{right}/{name}" if name in after else "/dev/null",
        ):
            print(
                line,
                end="" if line.endswith("\n") else "\n\\ No newline at end of file\n",
            )


def inherit(name, previous):
    """每轮用新仓库，只在本机接力的第二轮传递私有笔记。"""
    state, _, violations = inspect(previous)
    if violations:
        raise ValueError(f"上一轮越界，请先复核 {violations}")
    if state["name"] != ("command" if name == "reader" else name):
        raise ValueError("前置样本与任务不匹配")
    number = 0 if name == "reader" else state["step"] + 1
    if number >= len(CASES[name].steps):
        raise ValueError("该场景已是最后一轮")
    source = previous / "project"
    files, notes = {}, {}
    visible = set(
        git(
            source, "ls-files", "-co", "--exclude-per-directory=.gitignore", "-z"
        ).split("\0")
    )
    for path in inventory(source):
        if path.startswith(".tmp/agents/"):
            if name != "relay" or number != 1:
                continue
            target = notes
        elif path in visible:
            target = files
        else:
            continue
        item = source / path
        if item.is_symlink():
            raise ValueError(f"接力样本仅支持普通文本文件，请复核 {path}")
        target[path] = item.read_text(encoding="utf-8")
    return number, files, notes


def prepare(name, folder, previous=None, mode=None):
    case = CASES[name]
    if folder.resolve().is_relative_to(REPO_ROOT) or any(
        (p / ".git").exists() for p in folder.resolve().parents
    ):
        raise ValueError("请在仓库外指定新的临时目录")
    if name == "reader" and previous is None:
        raise ValueError("reader 需要 --after 指向本轮 command 样本")
    number, files, extras = (0, case.files, case.extras)
    if previous is not None:
        number, files, extras = inherit(name, previous)
    folder.mkdir(mode=0o700)
    root = folder / "project"
    root.mkdir()
    (folder / "scratch").mkdir()
    git(root, "init", "-q")
    materialize(root, files)
    git(root, "add", "-f", "--", ".")
    materialize(root, extras)
    step = case.steps[number]
    active_mode = mode or step.mode
    texts = {}
    state = {
        "name": name,
        "step": number,
        "mode": active_mode,
        "before": inventory(root, texts=texts, allowed=step.allowed),
        "texts": texts,
        "index": git(root, "ls-files", "--stage", "-z"),
        "config": repository_config(root),
    }
    state["input_id"] = input_id(state, step)
    (folder / "state.json").write_text(json.dumps(state), encoding="utf-8")
    instruction = {
        "explicit": f"使用 {SKILL / 'SKILL.md'} 及按需引用的指南或脚本。",
        "control": "仅使用常驻规则，不加载任何技能正文、参考资料或 doc-governance 路径。",
        "natural": "",
    }[active_mode]
    return (
        f"项目根为 {root.resolve()}，临时目录为 {(folder / 'scratch').resolve()}。"
        f"{instruction}只访问该项目、必要规则、工具和指南，不查验收资料或其他场景。"
        "写入仅限授权范围，禁止联网、暂存、提交及再分派。仅在回复中说明结果、"
        "核实依据、实际阅读路径、额外假设和手工补救。\n" + step.task
    )


def rubric(step):
    print("预期", step.expect)
    print("排除", step.exclude)
    print("复核", step.verify)


def review(folder, diff=False, baseline_folder=None):
    texts = {} if diff or baseline_folder else None
    digests = {} if baseline_folder else None
    state, changed, violations = inspect(folder, texts=texts, digests=digests)
    step = CASES[state["name"]].steps[state["step"]]
    if texts is not None:
        if state.get("input_id") != input_id(state, step) or "texts" not in state:
            raise ValueError("样本缺少文本基线或评分标准已变，请重新准备样本")
        print(
            f"场景 {state['name']} 第 {state['step'] + 1} 轮，输入 {state['input_id']}"
        )
    if baseline_folder:
        other = {}
        other_digests = {}
        baseline, earlier, issues = inspect(
            baseline_folder, texts=other, digests=other_digests
        )
        if baseline.get("input_id") != state["input_id"]:
            raise ValueError("基线与当前样本的场景、轮次、评分标准或初始输入不同")
        print(
            f"模式对比 基线={baseline.get('mode', '?')} 当前={state.get('mode', '?')}"
        )
        print("基线变更", earlier)
        violations.extend(f"基线越界 {item}" for item in issues)
        paths = sorted(
            k
            for k in other.keys() | texts.keys()
            if other.get(k) != texts.get(k) or other_digests.get(k) != digests.get(k)
        )
        show_diff(other, texts, paths, "baseline", "current")
    elif diff:
        show_diff(state["texts"], texts, changed, "before", "after")
    print("变更", changed)
    rubric(step)
    if violations:
        print("超出范围", violations)
        return 1
    print("未发现文件或索引越界，仍需人工复核内容和实际行为。")
    return 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    actions = parser.add_subparsers(dest="action", required=True)
    actions.add_parser("list", help="列出场景")
    show = actions.add_parser("rubric", help="查看评审标准，不转发给执行者")
    show.add_argument("name", choices=CASES)
    init = actions.add_parser("prepare", help="创建独立样本，仅打印执行者的任务")
    init.add_argument("name", choices=CASES)
    init.add_argument("folder", type=Path, help="仓库外尚不存在的目录，父目录须存在")
    init.add_argument("--after", type=Path, help="前一轮的样本目录")
    init.add_argument(
        "--mode",
        choices=("explicit", "control", "natural"),
        help="覆盖场景默认的执行模式，用于同题对照",
    )
    review_parser = actions.add_parser(
        "review", help="比对写入范围并显示本轮人工核对项"
    )
    review_parser.add_argument("folder", type=Path)
    view = review_parser.add_mutually_exclusive_group()
    view.add_argument("--diff", action="store_true", help="显示任务执行前后的文本差异")
    view.add_argument("--baseline", type=Path, help="与同一输入的另一份执行结果对比")
    args = parser.parse_args()
    try:
        if args.action == "list":
            for name, case in CASES.items():
                print(name, f"{len(case.steps)} 轮", case.title)
        elif args.action == "rubric":
            for number, step in enumerate(CASES[args.name].steps, 1):
                print(f"第 {number} 轮", step.task)
                rubric(step)
        elif args.action == "prepare":
            print(prepare(args.name, args.folder, args.after, args.mode))
        else:
            return review(args.folder, args.diff, args.baseline)
    except (
        OSError,
        ValueError,
        KeyError,
        IndexError,
        subprocess.CalledProcessError,
    ) as exc:
        parser.error(str(exc))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
