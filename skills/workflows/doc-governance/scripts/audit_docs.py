# /// script
# requires-python = ">=3.9"
# dependencies = ["PyYAML>=6,<7", "markdown-it-py>=3,<5"]
# ///
"""按显式 YAML 规则或零依赖快捷参数只读审计项目中的 Markdown 文档。"""

import argparse
from fnmatch import fnmatchcase
import os
import re
import stat
import sys
from pathlib import Path, PurePosixPath
from urllib.parse import unquote, urlsplit

try:
    import yaml
except ImportError:
    yaml = None

try:
    from markdown_it import MarkdownIt
except ImportError:
    MarkdownIt = None


def _require_yaml(context):
    if yaml is None:
        raise ValueError(
            f"{context}需要 PyYAML，请用 uv run 运行审计脚本，或改用 --links / --anchors 零依赖模式"
        )


def _unique_loader():
    class UniqueLoader(yaml.SafeLoader):
        def construct_object(self, node, deep=False):
            try:
                return super().construct_object(node, deep)
            except (ValueError, TypeError, LookupError, AttributeError, OverflowError):
                # 标量转换异常可能包含原值，只保留出错节点的位置。
                raise yaml.MarkedYAMLError(problem_mark=node.start_mark) from None

        def construct_mapping(self, node, deep=False):
            mapping = super().construct_mapping(node, deep)
            if len(mapping) != len(node.value):
                raise yaml.YAMLError("重复字段")
            return mapping

    return UniqueLoader


def read_mapping(text, label, line_offset=0):
    _require_yaml(label)
    try:
        data = yaml.load(text, Loader=_unique_loader())
    except yaml.YAMLError as error:
        mark = getattr(error, "problem_mark", None)
        location = f"第 {mark.line + 1 + line_offset} 行" if mark else ""
        raise ValueError(
            f"{label}{location}解析失败，请检查 YAML 语法、字段类型和重复字段"
        ) from None
    if not isinstance(data, dict):
        raise TypeError(f"{label}应为 YAML 映射，请检查缩进和字段")
    return data


def check_path(pattern, label):
    if (
        not isinstance(pattern, str)
        or not pattern.strip()
        or "\\" in pattern
        or Path(pattern).anchor
        or ".." in Path(pattern).parts
    ):
        raise ValueError(f"{label} 的路径无效，请使用项目内以 / 分隔的相对路径")


def check_patterns(patterns, label):
    if not isinstance(patterns, list) or not patterns:
        raise ValueError(f"{label} 需要非空的路径模式列表，请检查配置")
    for pattern in patterns:
        check_path(pattern, label)


def load_config(path):
    config = read_mapping(path.read_text(encoding="utf-8-sig"), "审计配置")
    rules = {"allowed_paths", "indexes", "frontmatter", "max_lines", "links", "anchors"}
    if config.keys() - rules - {"include", "exclude"}:
        raise ValueError("配置含未知字段，请对照审计指南检查拼写")
    for key in ("include", "exclude", "allowed_paths"):
        if key in config:
            check_patterns(config[key], key)
    for key in ("links", "anchors"):
        if not isinstance(config.get(key, False), bool):
            raise TypeError(f"{key} 应为布尔值，请使用 true 或 false")
    for key in ("indexes", "frontmatter", "max_lines"):
        if key not in config:
            continue
        if not isinstance(config[key], dict) or not config[key]:
            raise ValueError(f"{key} 应为非空映射，请按路径配置规则")
        for pattern, value in config[key].items():
            check_path(pattern, key)
            if key == "indexes":
                if (
                    any(c in pattern for c in "*?[")
                    or Path(pattern).as_posix() != pattern
                ):
                    raise ValueError("indexes 的键请使用精确路径，例如 docs/INDEX.md")
                check_patterns(value, key)
            elif key == "max_lines":
                if type(value) is not int or value < 1:
                    raise ValueError("max_lines 上限无效，请使用正整数")
            else:
                if not isinstance(value, dict) or not value:
                    raise ValueError("frontmatter 需要字段映射，请指定至少一个必填字段")
                for field, allowed in value.items():
                    if (
                        not isinstance(field, str)
                        or not field.strip()
                        or not isinstance(allowed, list)
                        or not all(isinstance(item, str) for item in allowed)
                    ):
                        raise ValueError(
                            "frontmatter 请使用字段名和允许的字符串列表，空列表表示仅检查必填"
                        )
    if not any(config.get(key) for key in rules):
        raise ValueError("没有启用检查，请至少配置一项审计规则")
    return config


def _match_segments(parts, pattern_parts):
    memo = {}

    def dp(i, j):
        key = (i, j)
        if key in memo:
            return memo[key]
        if j == len(pattern_parts):
            result = i == len(parts)
        elif pattern_parts[j] == "**":
            if j == len(pattern_parts) - 1:
                result = i < len(parts)
            else:
                result = any(dp(k, j + 1) for k in range(i, len(parts) + 1))
        elif i == len(parts):
            result = False
        else:
            result = fnmatchcase(parts[i], pattern_parts[j]) and dp(i + 1, j + 1)
        memo[key] = result
        return result

    return dp(0, 0)


def matches(path, patterns):
    if hasattr(path, "full_match"):
        return any(path.full_match(pattern, case_sensitive=True) for pattern in patterns)
    parts = PurePosixPath(path.as_posix()).parts
    return any(
        _match_segments(parts, PurePosixPath(pattern).parts) for pattern in patterns
    )


def walk_error(error):
    raise error


def documents(root, config):
    included = config.get("include", ["**"])
    excluded = config.get("exclude", [])
    if "**" in excluded:
        return
    # 只进入可能包含匹配文件的父目录。末尾的 ** 还覆盖任意深度的子目录。
    include_dirs = []
    for pattern in map(Path, included):
        include_dirs.extend(list(pattern.parents)[:-1])
        if pattern.name == "**":
            include_dirs.append(pattern)
    # 只有明确覆盖整棵子树的模式才能剪枝，docs/* 仍须遍历 docs/sub。
    skip_dirs = [".tmp/agents"]
    skip_dirs.extend(p.removesuffix("/**") for p in excluded if p.endswith("/**"))
    for directory, dirs, files in os.walk(root, onerror=walk_error):
        base = Path(directory).relative_to(root)
        dirs[:] = [
            d
            for d in dirs
            if d != ".git"
            and matches(base / d, include_dirs)
            and not matches(base / d, skip_dirs)
        ]
        for name in files:
            path = base / name
            if path.suffix.lower() not in (".md", ".markdown"):
                continue
            if not matches(path, included) or matches(path, excluded):
                continue
            # 不跟随符号链接，状态查询失败时保留 OSError。
            if stat.S_ISREG((root / path).lstat().st_mode):
                yield path


def _looks_like_yaml_mapping(header_lines):
    has_key = False
    for line in header_lines:
        stripped = line.strip()
        if not stripped or stripped.startswith("#"):
            continue
        if line[0] in (" ", "\t"):
            continue
        if re.match(r"^[A-Za-z0-9_.-]+[ \t]*:", line):
            has_key = True
        else:
            return False
    return has_key


def split_header(lines, required):
    if lines and lines[0].rstrip() == "---":
        for i in range(1, len(lines)):
            if lines[i].rstrip() == "---":
                header = "\n".join(lines[1:i])
                if not required:
                    # 普通分隔线之间也可能包含正文链接。
                    if yaml is None:
                        if not _looks_like_yaml_mapping(lines[1:i]):
                            break
                    else:
                        try:
                            read_mapping(header, "Frontmatter")
                        except (TypeError, ValueError):
                            break
                return header, lines[i + 1 :]
    return None, lines


def metadata_errors(header, rules):
    # 空列表只要求字段存在，其余枚举需同时满足。
    required = {}
    for fields in rules:
        for name, allowed in fields.items():
            previous = required.setdefault(name, None)
            if allowed:
                required[name] = (
                    allowed
                    if previous is None
                    else [v for v in previous if v in allowed]
                )
                if not required[name]:
                    raise ValueError(
                        f"元数据 {name} 没有共同允许值，请核对重叠的 frontmatter 规则"
                    )
    if header is None:
        yield "缺少完整的 Frontmatter，请用两行 --- 包围 YAML 元数据"
        return
    try:
        data = read_mapping(header, "Frontmatter", line_offset=1)
    except (TypeError, ValueError) as error:
        yield str(error)
        return
    for name, allowed in required.items():
        value = data.get(name)
        if (
            value is None
            or value in ([], {})
            or (isinstance(value, str) and not value.strip())
        ):
            yield f"元数据 {name} 缺失或为空，请补充该字段"
        elif allowed and value not in allowed:
            # 自定义字段及其允许值可能含凭据，仅展示文档状态的详情。
            if name != "status":
                yield f"元数据 {name} 不符合约定，请核对配置中的允许值（已隐藏）"
            else:
                actual = (
                    repr(value)
                    if isinstance(value, (str, int, float))
                    else type(value).__name__
                )
                yield f"元数据 {name}={actual} 不符合约定，请改为 {', '.join(map(repr, allowed))} 之一"


def inline_text(tokens):
    parts = []
    for token in tokens or ():
        if token.type in ("text", "code_inline"):
            parts.append(token.content)
        elif token.type == "softbreak":
            parts.append(" ")
        elif token.children:
            parts.append(inline_text(token.children))
    return "".join(parts)


def slugify_heading(title):
    slug = title.strip().lower()
    slug = re.sub(r"[^\w\s-]", "", slug)
    return re.sub(r"\s+", "-", slug)


def _normalize_ref_label(label):
    return re.sub(r"\s+", " ", label.strip()).lower()


def _parse_stdlib_blocks(lines):
    """无 markdown-it-py 时的标准库 CommonMark 子集解析（支持围栏/缩进代码块、标题和引用定义）。"""
    headings = []
    blocks = []
    refs = {}
    fence_char = None
    fence_len = 0
    para_start = None
    para_lines = []

    def flush_paragraph():
        nonlocal para_start, para_lines
        if para_lines:
            blocks.append((para_start, "\n".join(para_lines)))
            para_start = None
            para_lines = []

    for idx, line in enumerate(lines):
        if fence_char is not None:
            close = re.match(
                rf"^[ ]{{0,3}}{re.escape(fence_char)}{{{fence_len},}}[ \t]*$", line
            )
            if close:
                fence_char = None
                fence_len = 0
            continue

        fence = re.match(r"^[ ]{0,3}(`{3,}|~{3,})(.*)$", line)
        if fence and (fence.group(1)[0] == "~" or "`" not in fence.group(2)):
            flush_paragraph()
            fence_char = fence.group(1)[0]
            fence_len = len(fence.group(1))
            continue

        if not line.strip():
            flush_paragraph()
            continue

        if not para_lines and (line.startswith("    ") or line.startswith("\t")):
            continue

        atx = re.match(r"^[ ]{0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*$", line)
        if atx:
            flush_paragraph()
            raw = (atx.group(2) or "").strip()
            raw = re.sub(r"(?:^|[ \t])#+[ \t]*$", "", raw).strip()
            headings.append(raw)
            blocks.append((idx, raw))
            continue

        if para_lines and re.match(r"^[ ]{0,3}(=+|-+)[ \t]*$", line):
            title = " ".join(part.strip() for part in para_lines)
            headings.append(title)
            blocks.append((para_start, "\n".join(para_lines)))
            para_start = None
            para_lines = []
            continue

        if not para_lines:
            ref = re.match(
                r"^[ ]{0,3}\[([^\]]+)\]:[ \t]*(?:<([^>\n]+)>|([^\s]+))(?:\s+.*)?$",
                line,
            )
            if ref:
                label = _normalize_ref_label(ref.group(1))
                dest = ref.group(2) if ref.group(2) is not None else ref.group(3)
                refs.setdefault(label, dest)
                continue

        if not para_lines:
            para_start = idx
        para_lines.append(line)

    flush_paragraph()
    return headings, blocks, refs


def _strip_stdlib_inline(text):
    text = re.sub(r"!\[([^\]]*)\]\([^)]*\)", r"\1", text)
    text = re.sub(r"\[([^\]]+)\]\([^)]*\)", r"\1", text)
    text = re.sub(r"\[([^\]]+)\]\[[^\]]*\]", r"\1", text)
    text = re.sub(r"`([^`]*)`", r"\1", text)
    return re.sub(r"[*_~]", "", text)


def _scan_bracket_text(text, start):
    """从 '[' 位置起扫描到匹配的 ']'，跳过行内代码与转义。"""
    i = start + 1
    depth = 1
    n = len(text)
    while i < n:
        ch = text[i]
        if ch == "\\" and i + 1 < n:
            i += 2
            continue
        if ch == "`":
            run = 1
            while i + run < n and text[i + run] == "`":
                run += 1
            end = text.find("`" * run, i + run)
            if end != -1:
                i = end + run
                continue
            i += run
            continue
        if ch == "[":
            depth += 1
        elif ch == "]":
            depth -= 1
            if depth == 0:
                return text[start + 1 : i], i
        i += 1
    return None, start


def _scan_inline_dest(text, start):
    """从 '(' 位置解析行内链接目标与闭合 ')'。"""
    n = len(text)
    i = start + 1
    while i < n and text[i] in " \t\n\r":
        i += 1
    if i >= n:
        return None, start
    if text[i] == ")":
        return "", i
    if text[i] == "<":
        end = text.find(">", i + 1)
        if end == -1:
            return None, start
        dest = text[i + 1 : end]
        j = end + 1
        while j < n and text[j] != ")":
            j += 1
        return (dest, j) if j < n else (None, start)
    dest_start = i
    parens = 0
    while i < n:
        ch = text[i]
        if ch == "\\" and i + 1 < n:
            i += 2
            continue
        if ch in " \t\n\r":
            break
        if ch == "(":
            parens += 1
        elif ch == ")":
            if parens == 0:
                return text[dest_start:i], i
            parens -= 1
        i += 1
    dest = text[dest_start:i]
    while i < n and text[i] != ")":
        if text[i] == "\\" and i + 1 < n:
            i += 2
            continue
        i += 1
    return (dest, i) if i < n else (None, start)


def _iter_stdlib_links(text, refs):
    i = 0
    n = len(text)
    while i < n:
        ch = text[i]
        if ch == "\\" and i + 1 < n:
            i += 2
            continue
        if ch == "`":
            run = 1
            while i + run < n and text[i + run] == "`":
                run += 1
            end = text.find("`" * run, i + run)
            i = end + run if end != -1 else i + run
            continue
        is_image = ch == "!" and i + 1 < n and text[i + 1] == "["
        if is_image or ch == "[":
            bracket_pos = i + 1 if is_image else i
            label, close_pos = _scan_bracket_text(text, bracket_pos)
            if label is not None:
                kind = "image" if is_image else "link_open"
                nxt = close_pos + 1
                if nxt < n and text[nxt] == "(":
                    dest, end_pos = _scan_inline_dest(text, nxt)
                    if dest is not None:
                        yield kind, dest
                        i = end_pos + 1
                        continue
                elif nxt < n and text[nxt] == "[":
                    ref_label, ref_end = _scan_bracket_text(text, nxt)
                    if ref_label is not None:
                        key = _normalize_ref_label(ref_label or label)
                        if key in refs:
                            yield kind, refs[key]
                            i = ref_end + 1
                            continue
                else:
                    key = _normalize_ref_label(label)
                    if key in refs:
                        yield kind, refs[key]
                        i = close_pos + 1
                        continue
        i += 1


def _collect_slugs(titles):
    counts = {}
    slugs = set()
    for title in titles:
        base = slugify_heading(title)
        if not base:
            continue
        slug = base
        while slug in slugs:
            counts[base] = counts.get(base, 0) + 1
            slug = f"{base}-{counts[base]}"
        slugs.add(slug)
    return slugs


def heading_slugs(markdown, lines):
    if markdown is None:
        headings, _, _ = _parse_stdlib_blocks(lines)
        return _collect_slugs(_strip_stdlib_inline(h) for h in headings)
    tokens = markdown.parse("\n".join(lines))
    titles = []
    for i, token in enumerate(tokens):
        if token.type != "heading_open":
            continue
        if i + 1 >= len(tokens) or tokens[i + 1].type != "inline":
            continue
        titles.append(inline_text(tokens[i + 1].children))
    return _collect_slugs(titles)


def _split_local_href(kind, href, line):
    if not href:
        return None
    try:
        url = urlsplit(href)
    except ValueError:  # 外部 URL 的主机名格式错误也不属于本地检查。
        return None
    path = unquote(url.path)
    fragment = unquote(url.fragment)
    if not url.scheme and not url.netloc and not Path(path).anchor:
        if path or (kind == "link_open" and fragment):
            return kind, path, fragment, line
    return None


def relative_links(markdown, lines, offset):
    if markdown is None:
        _, blocks, refs = _parse_stdlib_blocks(lines)
        for start_idx, block_text in blocks:
            line = offset + start_idx + 1
            for kind, href in _iter_stdlib_links(block_text, refs):
                item = _split_local_href(kind, href, line)
                if item is not None:
                    yield item
        return
    for block in markdown.parse("\n".join(lines)):
        for token in block.children or ():
            if token.type not in ("link_open", "image"):
                continue
            href = token.attrGet("href" if token.type == "link_open" else "src")
            line = offset + (block.map[0] if block.map else 0) + 1
            item = _split_local_href(token.type, href, line)
            if item is not None:
                yield item


class PrivateLinkError(Exception):
    """链接经过项目自留地，禁止继续解析。"""


def resolve_link(root, parent, target, entries, aliases=()):
    """逐段解析，遇到自留地、越界或循环时停下。"""
    current = root / parent
    pending = list(reversed(Path(target).parts))
    # Path.parts 会丢掉末尾的 / 和 /.，两者都要求目标是目录。
    needs_dir = target.endswith(("/", "/."))
    hops = 0
    while pending:
        part = pending.pop()
        if part == "..":
            if current == root:
                return None
            current = current.parent
            continue
        # .tmp 或 agents 本身也可能是符号链接，展开前就要拦截。
        if (part == "agents" and current == root / ".tmp") or (
            part == ".tmp" and current == root and pending and pending[-1] == "agents"
        ):
            raise PrivateLinkError
        # 大小写不敏感的卷上 exists() 也会接受拼写不同的路径。
        if current not in entries:
            entries[current] = set(os.listdir(current))
        if part not in entries[current]:
            raise FileNotFoundError
        if (current / part).is_symlink():
            hops += 1
            if hops > 40:
                return None
            raw_link = os.readlink(current / part)
            if not pending and raw_link.endswith(("/", "/.")):
                needs_dir = True
            link = Path(raw_link)
            if link.is_absolute():
                for prefix in (root, *aliases):
                    if link.is_relative_to(prefix):
                        link = link.relative_to(prefix)
                        break
                else:
                    return None
                current = root
            pending.extend(reversed(link.parts))
        else:
            current /= part
            if (pending or needs_dir) and not current.is_dir():
                raise NotADirectoryError
    return current.relative_to(root)


def audit(project, config):
    root = project.resolve(strict=True)
    # 只验证用户指定的入口和系统别名，不对文档中的任意链接调用 resolve()。
    aliases = [project.absolute()]
    if sys.platform == "darwin":
        for alias in (Path("/tmp"), Path("/var")):
            base = alias.resolve()
            if root.is_relative_to(base):
                aliases.append(alias / root.relative_to(base))
    files = sorted(documents(root, config))
    if not files:
        raise ValueError("未选中 Markdown 文档，请检查项目路径和 include、exclude")
    allowed = config.get("allowed_paths")
    indexes = config.get("indexes", {})
    check_links = config.get("links", False)
    check_anchors = config.get("anchors", False)
    registered = {}
    entries = {}
    slug_cache = {}
    pending_anchors = []
    markdown = MarkdownIt("commonmark") if MarkdownIt is not None else None
    errors = []
    notices = []

    for path in files:
        name = path.as_posix()
        if allowed and not matches(path, allowed):
            errors.append(f"{name} 不在允许范围，请核对归属或路径白名单")
        limits = [
            v for p, v in config.get("max_lines", {}).items() if matches(path, [p])
        ]
        fields = [
            v for p, v in config.get("frontmatter", {}).items() if matches(path, [p])
        ]
        if not (limits or fields or name in indexes or check_links or check_anchors):
            continue
        try:
            lines = (root / path).read_text(encoding="utf-8-sig").splitlines()
        except UnicodeDecodeError:
            raise ValueError(f"{name} 无法按 UTF-8 读取，请检查文档编码") from None
        if limits and len(lines) > min(limits):
            errors.append(
                f"{name} 共 {len(lines)} 行，超过 {min(limits)} 行，请精简或拆分"
            )
        header, body = split_header(lines, bool(fields))
        if fields:
            errors.extend(f"{name} {msg}" for msg in metadata_errors(header, fields))
        if name in indexes:
            registered[name] = set()
        if check_links or check_anchors or name in indexes:
            body_offset = len(lines) - len(body)
            if check_anchors:
                slug_cache[path] = heading_slugs(markdown, body)
            for kind, href, fragment, line in relative_links(
                markdown, body, body_offset
            ):
                if kind == "image" and not check_links:
                    continue
                if not href:
                    if check_anchors and fragment and fragment not in slug_cache[path]:
                        errors.append(
                            f"{name}:{line} 引用 '#{fragment}' 锚点不存在，请核对本页标题"
                        )
                    continue
                validate_path = check_links or (check_anchors and bool(fragment))
                if not validate_path and name not in indexes:
                    continue
                try:
                    target = resolve_link(root, path.parent, href, entries, aliases)
                except PrivateLinkError:
                    if validate_path:
                        errors.append(
                            f"{name}:{line} 引用 {href!r} 指向自留地 .tmp/agents/，正式文档不得依赖自留地"
                        )
                    continue
                except (FileNotFoundError, NotADirectoryError) as error:
                    if validate_path:
                        reason = (
                            "将文件当作目录，请核对路径和末尾斜杠"
                            if isinstance(error, NotADirectoryError)
                            else "不存在或大小写不符，请核对相对路径和各级名称"
                        )
                        errors.append(f"{name}:{line} 引用 {href!r} {reason}")
                    continue
                if target is None:
                    if validate_path:
                        errors.append(
                            f"{name}:{line} 引用 {href!r} 越界或循环，请改用项目内路径"
                        )
                    continue
                if (
                    check_anchors
                    and kind == "link_open"
                    and fragment
                    and target.suffix.lower() in (".md", ".markdown")
                    and stat.S_ISREG((root / target).lstat().st_mode)
                ):
                    reference = f"{name}:{line} 引用 '{href}#{fragment}'"
                    pending_anchors.append((target, fragment, reference))
                if name in indexes and kind == "link_open":
                    registered[name].add(target.as_posix())
    # 只使用本次扫描提取的标题，避免沿链接额外打开目标文档。
    for target, fragment, reference in pending_anchors:
        if target not in slug_cache:
            notices.append(f"{reference} 路径有效，目标文档不在扫描范围，未核验锚点")
        elif fragment not in slug_cache[target]:
            errors.append(f"{reference} 锚点不存在，请核对目标文档标题")
    for index, patterns in indexes.items():
        if index not in registered:
            errors.append(f"{index} 索引不存在或未纳入检查，请核对索引路径和检查范围")
            continue
        for path in files:
            if (
                path.as_posix() != index
                and matches(path, patterns)
                and path.as_posix() not in registered[index]
            ):
                errors.append(f"{path.as_posix()} 未登记，请在 {index} 添加相对链接")
    return len(files), errors, notices


class Parser(argparse.ArgumentParser):
    def error(self, message):
        # argparse 的原始错误可能包含参数值。
        reason = "命令行参数无效"
        if "--config" in message:
            reason = "请用 --config 指定配置路径"
        elif "项目路径" in message:
            reason = "缺少项目路径"
        self.exit(2, f"[错误] {reason}，请使用 --help 查看用法。\n")


def main():
    parser = Parser(description=__doc__, add_help=False, allow_abbrev=False)
    parser.add_argument(
        "root", type=Path, metavar="项目路径", help="作为相对路径基准的项目目录"
    )
    parser.add_argument(
        "--config",
        type=Path,
        metavar="配置路径",
        help="显式指定 YAML 配置文件",
    )
    parser.add_argument(
        "--links",
        action="store_true",
        help="无需配置文件，直接检查相对链接",
    )
    parser.add_argument(
        "--anchors",
        action="store_true",
        help="无需配置文件，检查扫描范围内的 Markdown 标题锚点",
    )
    parser.add_argument(
        "--exclude",
        action="append",
        metavar="路径模式",
        help="配合 --links 或 --anchors 排除路径模式，可重复指定",
    )
    parser.add_argument("-h", "--help", action="help", help="显示帮助并退出")
    try:
        args, extra = parser.parse_known_args()
        if extra:
            option = extra[0].partition("=")[0]
            reason = "存在多余参数"
            if "--" not in sys.argv and re.fullmatch(
                r"--[A-Za-z][A-Za-z0-9_-]*", option
            ):
                reason = f"未知选项 {option}"
            parser.exit(2, f"[错误] {reason}，请使用 --help 查看用法。\n")
        if args.config is not None and (args.links or args.anchors or args.exclude):
            parser.exit(
                2,
                "[错误] --config 不能与 --links、--anchors 或 --exclude 同时使用，请使用 --help 查看用法。\n",
            )
        if args.config is not None:
            config = load_config(args.config)
        elif args.links or args.anchors:
            config = {"links": args.links, "anchors": args.anchors}
            if args.exclude:
                check_patterns(args.exclude, "exclude")
                config["exclude"] = args.exclude
        else:
            parser.exit(
                2,
                "[错误] 请用 --config 指定配置路径，或用 --links / --anchors 快速检查，请使用 --help 查看用法。\n",
            )
        count, errors, notices = audit(args.root, config)
    except (OSError, TypeError, ValueError, RecursionError) as error:
        print(
            f"[错误] {error}。请检查路径、权限、UTF-8 编码和审计规则。", file=sys.stderr
        )
        return 2
    for notice in notices:
        print(f"[提示] {notice}", file=sys.stderr)
    for issue in errors:
        print(f"[错误] {issue}", file=sys.stderr)
    print(f"已检查 {count} 篇文档，发现 {len(errors)} 个问题。")
    return int(bool(errors))


if __name__ == "__main__":
    sys.exit(main())
