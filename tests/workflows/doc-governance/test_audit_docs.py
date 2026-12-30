"""用临时项目验证审计脚本的公开命令行行为。"""

import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from textwrap import dedent

REPO_ROOT = Path(__file__).resolve().parents[3]
SCRIPT = REPO_ROOT / "skills/workflows/doc-governance/scripts/audit_docs.py"


class AuditTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name) / "example project"
        self.root.mkdir()
        self.config = self.root.parent / "rules.yml"

    def put(self, name, content=""):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(dedent(content).lstrip("\n"), encoding="utf-8")
        return path

    def audit(self, config, expected, *extra):
        command = [
            "uv",
            "run",
            "--no-project",
            "--no-config",
            str(SCRIPT),
            str(self.root),
        ]
        if config is not None:
            self.config.write_text(dedent(config), encoding="utf-8")
            command.extend(["--config", str(self.config)])
        command.extend(extra)
        result = subprocess.run(
            command, check=False, cwd=self.root.parent, capture_output=True, text=True
        )
        self.assertEqual(result.returncode, expected, result.stderr + result.stdout)
        self.assertNotIn("Traceback", result.stderr)
        if expected:
            self.assertIn("[错误]", result.stderr)
        return result.stderr

    def test_scope_and_allowed_paths(self):
        self.put("README.md")
        self.put("packages/core/README.md")
        self.put("packages/core/NOTES.md")
        self.put("packages/deeper/module/README.md")
        self.put("packages/vendor/sub/ignored.md")
        self.put("outside.md")
        self.put("packages/core/main.py")
        issues = self.audit(
            """
            include: [README.md, "packages/**/*.md"]
            exclude: ["packages/vendor/**"]
            allowed_paths: [README.md, "packages/*/README.md"]
        """,
            1,
        )
        self.assertIn("packages/core/NOTES.md", issues)
        self.assertIn("packages/deeper/module/README.md", issues)
        self.assertNotIn("packages/core/README.md", issues)
        for name in ("ignored.md", "outside.md", "main.py"):
            self.assertNotIn(name, issues)

    def test_custom_index_needs_a_real_link(self):
        config = 'indexes:\n  book/map.md: ["book/**/*.md"]'
        self.put("book/items/a b.md")
        self.put(
            "book/map.md",
            """
            [接口][ref]

            [ref]: items/a%20b.md#example
        """,
        )
        self.audit(config, 0)
        self.put("book/items/unlisted.md")
        self.put(
            "book/map.md",
            """
            [接口](./items/a%20b.md)
            ![图](items/unlisted.md)
            `[文档](items/unlisted.md)`
        """,
        )
        issues = self.audit(config, 1)
        self.assertIn("book/items/unlisted.md", issues)
        self.assertNotIn("a b.md", issues)
        self.assertIn("book/map.md", issues)
        self.assertIn("missing.md", self.audit('indexes: {missing.md: ["**/*.md"]}', 1))

    def test_single_level_excludes_do_not_prune_subtrees(self):
        self.put("README.md", "[根目录](broken.md)")
        self.put("docs/direct.md", "[第一层](broken.md)")
        self.put("docs/sub/a.md", "[第二层](broken.md)")
        for pattern, expected in (
            ("docs/*", {"README.md", "docs/sub/a.md"}),
            ("*", {"docs/direct.md", "docs/sub/a.md"}),
            ("docs/**", {"README.md"}),
        ):
            with self.subTest(pattern=pattern):
                issues = self.audit(f'exclude: ["{pattern}"]\nlinks: true', 1)
                for path in ("README.md", "docs/direct.md", "docs/sub/a.md"):
                    self.assertEqual(path in issues, path in expected, issues)
        self.audit('exclude: ["**"]\nlinks: true', 2)

    def test_include_skips_only_unrelated_unreadable_directories(self):
        self.put("README.md")
        self.put("packages/core/README.md", "[失效](missing.md)")
        locked = self.put("packages/core/private/page.md").parent
        locked.chmod(0)
        self.addCleanup(locked.chmod, 0o700)
        if os.access(locked, os.R_OK):
            self.skipTest("当前用户仍能读取无权限目录")

        self.audit("include: [README.md]\nlinks: true", 0)
        issues = self.audit('include: ["packages/*/README.md"]\nlinks: true', 1)
        self.assertIn("packages/core/README.md", issues)
        for pattern in ("packages/**", "packages/**/*.md"):
            with self.subTest(pattern=pattern):
                issues = self.audit(f'include: ["{pattern}"]\nlinks: true', 2)
                self.assertIn("packages/core/private", issues)

    def test_file_stat_failure_is_an_execution_error(self):
        self.put("README.md")
        folder = self.put("docs/page.md").parent
        # 允许列目录，但禁止查询目录内文件的状态。
        folder.chmod(0o400)
        self.addCleanup(folder.chmod, 0o700)
        if os.access(folder, os.X_OK):
            self.skipTest("当前用户仍能访问目录内的文件")

        self.assertIn("page.md", self.audit("links: true", 2))
        self.audit("exclude: [docs/page.md]\nlinks: true", 0)

    def test_invalid_directory_links_do_not_count_for_indexes(self):
        self.put("guide.md")
        self.put("other.md")
        self.put("docs/page.md")
        (self.root / "alias").symlink_to("guide.md")
        (self.root / "broken").symlink_to("guide.md/")
        (self.root / "folder").symlink_to("docs", target_is_directory=True)
        index = 'indexes: {INDEX.md: ["*.md"]}'
        invalid = (
            "guide.md/",
            "guide.md/.",
            "guide.md/../other.md",
            "alias/",
            "broken",
        )
        self.put("INDEX.md", " ".join(f"[错误]({path})" for path in invalid))
        issues = self.audit(index + "\nlinks: true", 1)
        for path in invalid:
            self.assertIn(f"引用 {path!r}", issues)
        for path in ("guide.md", "other.md"):
            self.assertIn(f"{path} 未登记", issues)
        self.assertIn("guide.md 未登记", self.audit(index, 1))

        self.put("INDEX.md", "[文件](alias) [目录](folder/) [上级](docs/../other.md)")
        self.audit(index + "\nlinks: true", 0)

    def test_link_and_index_require_exact_case(self):
        self.put("docs/specs/IPC.md")
        self.put("src/Lib.py")
        config = 'links: true\nindexes: {docs/INDEX.md: ["docs/specs/*.md"]}'
        self.put("docs/INDEX.md", "[协议](specs/ipc.md) [实现](../Src/Lib.py)")
        issues = self.audit(config, 1)
        self.assertIn("specs/ipc.md", issues)
        self.assertIn("../Src/Lib.py", issues)
        self.assertIn("docs/specs/IPC.md", issues)
        self.assertIn("大小写", issues)
        self.put("docs/INDEX.md", "[协议](specs/IPC.md) [实现](../src/Lib.py)")
        self.audit(config, 0)

    def test_overlapping_metadata_rules_report_each_field_once(self):
        self.put("docs/specs/a.md", "---\nstatus: draft\n---")
        self.put("docs/specs/b.md", "---\nstatus: living\nowner: team\n---")
        issues = self.audit(
            """
            frontmatter:
              "docs/**/*.md":
                status: [living, frozen, deprecated]
                owner: []
              "docs/specs/*.md":
                status: [living, deprecated]
                owner: []
            """,
            1,
        )
        self.assertEqual(issues.count("docs/specs/a.md"), 2)
        self.assertEqual(issues.count("owner"), 1)
        self.assertEqual(issues.count("status"), 1)
        for text in ("draft", "living", "deprecated"):
            self.assertIn(text, issues)
        self.assertNotIn("frozen", issues)
        self.assertNotIn("b.md", issues)

    def test_metadata_does_not_echo_sensitive_values(self):
        for field in ("api_token", "database_url", "webhook", "custom_field"):
            with self.subTest(field=field):
                self.put("page.md", f"---\n{field}: private-example\n---")
                config = f"frontmatter:\n  '*.md':\n    {field}: [allowed-example]"
                issues = self.audit(config, 1)
                self.assertIn(field, issues)
                self.assertNotIn("private-example", issues)
                self.assertNotIn("allowed-example", issues)

    def test_yaml_conversion_errors_hide_values(self):
        for tag in ("!!int", "!!bool", "!!timestamp"):
            with self.subTest(tag=tag):
                value = f"{tag} private-example"
                self.put("page.md", f"---\napi_token: {value}\n---")
                doc = self.audit("frontmatter: {'*.md': {api_token: []}}", 1)
                config = self.audit(f"links: {value}", 2)
                self.assertNotIn("private-example", doc + config)
                self.assertIn("page.md", doc)
                self.assertIn("第 2 行", doc)
                self.assertIn("审计配置", config)
                self.assertIn("第 1 行", config)

    def test_incompatible_metadata_rules_are_configuration_errors(self):
        self.put("docs/a.md", "---\nstatus: living\n---")
        issues = self.audit(
            """
            frontmatter:
              "**/*.md": {status: [living]}
              "docs/*.md": {status: [frozen]}
            """,
            2,
        )
        self.assertIn("status", issues)

    def test_metadata_and_line_limit(self):
        config = """
            frontmatter:
              "api/**/*.md":
                status: [living, deprecated]
                owner: []
            max_lines:
              "**/*.md": 10
              README.md: 2
        """
        self.put("README.md", "one\ntwo\n")
        self.put("api/current.md", "---\nstatus: living\nowner: team\n---\n# API")
        self.audit(config, 0)
        self.put("README.md", "one\ntwo\nthree")
        self.put("api/invalid.md", "---\nstatus: draft\nowner: '  '\n---")
        self.put("api/no-header.md", "# 文档")
        self.put("api/bad-yaml.md", "---\nstatus: [\n---")
        self.put("api/missing.md", "---\nstatus: living\n---")
        issues = self.audit(config, 1)
        for text in (
            "README.md",
            "status",
            "owner",
            "no-header.md",
            "bad-yaml.md",
            "missing.md",
        ):
            self.assertIn(text, issues)
        self.assertNotIn("current.md", issues)

    def test_local_links_and_markdown_examples(self):
        self.put(
            "manual/page.md",
            """
            [源码](../app/main.py?mode=test#L2)
            ![图片](../assets/a%20b.svg)
            [主页][home]

            [home]: ../README.md

            [站点](/start) [外链](https://example.invalid/a) [节](#abc) [空目标]()
            [邮件](mailto:test@example.invalid) [CDN](//example.invalid/a)
            `[行内](inline.md)`

            ~~~markdown
            [示例](fake.md)
            ~~~

                [缩进](indented.md)
        """,
        )
        self.put("README.md")
        self.put("app/main.py")
        self.put("assets/a b.svg")
        self.audit("links: true", 0)
        self.put(
            "manual/bad.md",
            "[缺失](missing.md#anchor) ![图](lost.svg) [源码](absent.py)",
        )
        issues = self.audit("links: true", 1)
        for name in ("missing.md", "lost.svg", "absent.py"):
            self.assertIn(name, issues)

    def test_symlinks_and_escapes(self):
        self.put("internal/info.md")
        self.put("../outside/a.md", "[不应读取](sentinel.md)")
        (self.root / "ext").symlink_to("../outside", target_is_directory=True)
        (self.root / "jump.md").symlink_to("../outside/a.md")
        (self.root / "alias").symlink_to("internal", target_is_directory=True)
        (self.root / "self").symlink_to("self")
        self.put(
            "README.md",
            """
            [正常](alias/info.md)
            [越界](../outside/a.md)
            [间接越界](ext/a.md)
            [文件链接](jump.md)
            [循环](self)
        """,
        )
        issues = self.audit("links: true", 1)
        for target in ("../outside/a.md", "ext/a.md", "jump.md", "self"):
            self.assertIn(target, issues)
        self.assertNotIn("sentinel.md", issues)
        self.assertNotIn("alias/info.md", issues)

    def test_link_locations_with_header_and_thematic_breaks(self):
        self.put(
            "page.md", "---\nowner: team\n---\n\n# Page\n\n图标\n![图](icon.svg)\n"
        )
        self.put("notes.md", "---\n\n[说明](guide.md)\n\n---\n")
        issues = self.audit("links: true", 1)
        self.assertIn("page.md:7 ", issues)
        self.assertIn("notes.md:3 ", issues)

    def test_absolute_symlinks_under_project_alias(self):
        alias = self.root.parent / "project link"
        alias.symlink_to(self.root, target_is_directory=True)
        self.put("inside.md")
        self.put("../outside.md")
        self.put("../project link backup/inside.md")
        (self.root / "ok").symlink_to(alias / "inside.md")
        (self.root / "escape").symlink_to(alias / ".." / "outside.md")
        (self.root / "prefix").symlink_to(
            alias.parent / "project link backup/inside.md"
        )
        self.put("README.md", "[有效](ok) [越界](escape) [同名前缀](prefix)")
        self.root = alias
        issues = self.audit("links: true", 1)
        self.assertNotIn("'ok'", issues)
        self.assertIn("'escape'", issues)
        self.assertIn("'prefix'", issues)

    @unittest.skipUnless(sys.platform == "darwin", "macOS 系统目录别名")
    def test_macos_absolute_tmp_symlink(self):
        with tempfile.TemporaryDirectory(dir="/tmp") as tmp:
            self.root = Path(tmp).resolve(strict=True)
            self.put("inside.md")
            (self.root / "alias").symlink_to(Path(tmp) / "inside.md")
            self.put("README.md", "[有效](alias)")
            self.audit("links: true", 0)

    def test_excluded_files_are_not_read(self):
        self.put("README.md")
        self.put("generated/binary.md").write_bytes(b"\xff")
        self.audit('exclude: ["generated/**"]\nlinks: true', 0)
        self.assertIn("generated/binary.md", self.audit("links: true", 2))

    def test_anchors_only_read_selected_documents(self):
        self.put("generated/guide.markdown").write_bytes(b"\xff")
        self.put(".git/notes.md").write_bytes(b"\xff")
        (self.root / "alias").symlink_to("generated/guide.markdown")
        self.put("README.md", "[指南](alias#start) [笔记](.git/notes.md#draft)")
        for config, flags in (
            ("include: [README.md]\nanchors: true", ()),
            (None, ("--links", "--anchors", "--exclude", "generated/**")),
        ):
            with self.subTest(config=config):
                notices = self.audit(config, 0, *flags)
                self.assertEqual(notices.count("未核验"), 2, notices)
                self.assertIn("README.md:1", notices)
                self.assertIn("alias#start", notices)
                self.assertIn(".git/notes.md#draft", notices)
                self.assertNotIn("[错误]", notices)

        self.put("generated/guide.markdown", "# Start")
        self.assertNotIn("alias#start", self.audit("anchors: true", 0))
        self.put("README.md", "[失效](alias#absent)")
        self.assertIn("锚点不存在", self.audit("anchors: true", 1))
        self.put("README.md", "[缺页](generated/missing.md#start)")
        issues = self.audit("include: [README.md]\nanchors: true", 1)
        self.assertIn("不存在", issues)
        self.assertNotIn("未核验", issues)

    def test_agent_workspace_is_private_to_project_root(self):
        self.put("README.md", "正文提及 `.tmp/agents/plan.md` 不算依赖。")
        self.put(".tmp/agents/E01/T01.md").write_bytes(b"\xff")
        self.put(".tmp/agents/plan.md")
        self.put(".tmp/agents/chart.png")
        (self.root / "shortcut.md").symlink_to(".tmp/agents/plan.md")
        self.audit("links: true", 0)
        self.put(".tmp/other.md", "[同级](missing.md)")
        self.put("demo/.tmp/agents/example.md", "[示例](missing.md)")
        issues = self.audit("links: true", 1)
        self.assertIn(".tmp/other.md", issues)
        self.assertIn("demo/.tmp/agents/example.md", issues)

        self.put(".tmp/other.md")
        self.put("demo/.tmp/agents/example.md")
        self.put(
            "docs/ok.md",
            "[同级](../.tmp/other.md) [示例](../demo/.tmp/agents/example.md)",
        )
        self.audit("links: true", 0)

        self.put(
            "docs/bad.md",
            "[计划](../.tmp/agents/plan.md) [目录](../.tmp/agents/) "
            "![图](../.tmp/agents/chart.png) [快捷](../shortcut.md)",
        )
        issues = self.audit("links: true", 1)
        for href in (
            "../.tmp/agents/plan.md",
            "../.tmp/agents/",
            "../.tmp/agents/chart.png",
            "../shortcut.md",
        ):
            self.assertIn(href, issues)
        self.assertIn("自留地", issues)

    def test_private_hops_stop_before_entering_workspace(self):
        public = self.put("public.md", "# Public")
        private = self.put(".tmp/agents/notes.md").parent
        (private / "back.md").symlink_to(public)
        (self.root / "relay").symlink_to(".tmp/agents/back.md")
        (self.root / "shortcut").symlink_to("relay")
        (self.root / "temp").symlink_to(".tmp", target_is_directory=True)
        paths = (
            ".tmp/agents/back.md",
            ".tmp/agents/../../public.md",
            "shortcut",
            "temp/agents/notes.md",
            ".tmp/agents/missing.md",
        )
        self.put("README.md", " ".join(f"[链接]({p}#public)" for p in paths))
        private.chmod(0)
        self.addCleanup(private.chmod, 0o700)
        for flag in ("--links", "--anchors"):
            with self.subTest(flag=flag):
                issues = self.audit(None, 1, flag)
                for path in paths:
                    self.assertIn(f"引用 {path!r} 指向自留地", issues)

    def test_private_directory_symlink_cannot_register_public_page(self):
        public = self.put("docs/public.md", "# Public")
        (self.root / ".tmp").mkdir()
        (self.root / ".tmp/agents").symlink_to(public.parent, target_is_directory=True)
        self.put("README.md", "[跳转](.tmp/agents/public.md#public)")
        issues = self.audit('anchors: true\nindexes: {README.md: ["docs/*.md"]}', 1)
        self.assertIn("自留地", issues)
        self.assertIn("docs/public.md 未登记", issues)

    def test_argument_errors_identify_the_problem(self):
        missing = self.audit(None, 2)
        extra = self.audit("links: true", 2, "--typo")
        self.assertIn("--config", missing)
        self.assertIn("--typo", extra)
        self.assertIn("--help", extra)

    def test_argument_errors_hide_values(self):
        for extra in (
            ("--token=private-example",),
            ("--token", "private-example"),
            ("--token", "--private-example"),
            ("--conf=private-example",),
            ("private-example",),
            ("--", "--private-example"),
            ("--help=private-example",),
        ):
            with self.subTest(extra=extra):
                issues = self.audit("links: true", 2, *extra)
                self.assertNotIn("private-example", issues)
                self.assertIn("--help", issues)
                if extra[0].startswith("--token"):
                    self.assertIn("--token", issues)

    def test_invalid_config(self):
        self.put("README.md")
        for config in (
            "",
            "bad: [",
            "unknown: true",
            "links: true\nlinks: false",
            "links: 'yes'",
            "links: false",
            "include: ['none/**']\nlinks: true",
            "allowed_paths: '*.md'",
            "allowed_paths: ['../*.md']",
            "indexes: {index.md: '*.md'}",
            "max_lines: {README.md: true}",
            "frontmatter: {'*.md': {owner: null}}",
        ):
            with self.subTest(config=config):
                self.audit(config, 2)

    def test_only_requested_rules_run_and_project_is_read_only(self):
        self.put("manual/old.md", "[失效](missing.md)")
        self.put("docs.yml", "links: true")

        def snapshot():
            return {
                p.relative_to(self.root): (p.read_bytes(), p.stat().st_mtime_ns)
                if p.is_file()
                else None
                for p in self.root.rglob("*")
            }

        before = snapshot()
        self.audit("max_lines: {'**/*.md': 1}", 0)
        self.audit("links: true", 1)
        self.audit("invalid: true", 2)
        self.assertEqual(before, snapshot())

    def test_anchors_validation_and_slug_rules(self):
        self.put(
            "README.md",
            """
            [同页英文](#quick-start)
            [同页中文](#使用-说明-1)
            [重复标题](#repeat-1)
            [跨页](docs/guide.md#%E4%B8%AD%E6%96%87%E6%A0%87%E9%A2%98)
            [源码](app/main.py#L2)

            ## Quick Start

            ## 使用 说明 1

            ## Repeat

            ## Repeat

            ```md
            # Not A Heading
            ```
            """,
        )
        self.put("docs/guide.md", "# 中文标题\n")
        self.put("app/main.py", "print('ok')\n")
        self.audit("anchors: true", 0)

        self.put("README.md", "[失效同页](#missing) [失效跨页](docs/guide.md#absent)")
        issues = self.audit("anchors: true", 1)
        self.assertIn("'#missing'", issues)
        self.assertIn("'docs/guide.md#absent'", issues)

        self.put("README.md", "[断链锚点](docs/absent.md#sec)")
        self.audit("anchors: true", 1)

    def test_duplicate_headings_skip_taken_suffixes(self):
        self.put(
            "README.md",
            """
            [显式在先](#guide-2) [重复在先](#topic-1-1)

            ## Guide
            ## Guide-1
            ## Guide
            ## Topic
            ## Topic
            ## Topic-1
            """,
        )
        self.audit("anchors: true", 0)

    def test_cli_quick_flags_and_mutual_exclusion(self):
        self.put("README.md", "[有效](#ok)\n\n## OK\n")
        self.put("ignored/bad.md", "[缺失](missing.md)")
        self.audit(None, 0, "--links", "--anchors", "--exclude", "ignored/**")
        self.audit("links: true", 2, "--links")

    def test_git_worktree_audit_and_boundary_checks(self):
        env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        env.update(
            GIT_CONFIG_NOSYSTEM="1",
            GIT_CONFIG_GLOBAL=os.devnull,
            GIT_AUTHOR_NAME="Test",
            GIT_AUTHOR_EMAIL="test@example.invalid",
            GIT_COMMITTER_NAME="Test",
            GIT_COMMITTER_EMAIL="test@example.invalid",
        )
        main_repo = self.root / "main"
        main_repo.mkdir()
        (main_repo / "README.md").write_text(
            "# Demo\n\n[指南](docs/guide.md#基本用法)\n", encoding="utf-8"
        )
        (main_repo / "docs").mkdir()
        (main_repo / "docs/guide.md").write_text(
            "# 指南\n\n## 基本用法\n", encoding="utf-8"
        )
        (main_repo / "outside.md").write_text("# Main Only\n", encoding="utf-8")
        for cmd in (
            ["git", "init", "-q"],
            ["git", "add", "README.md", "docs/guide.md"],
            ["git", "commit", "-q", "-m", "init"],
        ):
            subprocess.run(cmd, cwd=main_repo, env=env, check=True)

        worktree = self.root / "wt"
        subprocess.run(
            ["git", "worktree", "add", "-q", "-b", "feat-a", str(worktree)],
            cwd=main_repo,
            env=env,
            check=True,
        )
        self.assertTrue((worktree / ".git").is_file())

        self.root = worktree
        self.audit(None, 0, "--links", "--anchors")

        (worktree / "escape.md").symlink_to(main_repo / "outside.md")
        (worktree / "README.md").write_text(
            "# Demo\n\n[指南](docs/guide.md#旧用法) [越界](escape.md)\n",
            encoding="utf-8",
        )
        issues = self.audit(None, 1, "--links", "--anchors")
        self.assertIn("docs/guide.md#旧用法", issues)
        self.assertIn("escape.md", issues)

    def test_zero_dependency_python_mode_for_links_and_anchors(self):
        self.put(
            "README.md",
            """
            ---
            owner: team
            ---

            # 主页

            [指南](docs/guide.md#基本用法)
            [同页](#重复-1)
            [引用][ref]
            `[行内代码忽略](missing.md)`

            [ref]: docs/guide.md#%E4%B8%AD%E6%96%87

            ```md
            # Not A Heading
            [围栏忽略](missing.md)
            ```

                [缩进忽略](missing.md)

            ## 重复
            ## 重复
            """,
        )
        self.put("docs/guide.md", "# 指南\n\n## 基本用法\n\n## 中文\n")
        self.put("notes.md", "---\n\n[正文分隔线内断链](missing.md)\n\n---\n")
        self.put(".tmp/agents/draft.md", "# Draft\n")

        def run_python(python_exe, *args):
            return subprocess.run(
                [python_exe, "-B", str(SCRIPT), str(self.root), *args],
                check=False,
                cwd=self.root.parent,
                capture_output=True,
                text=True,
            )

        interpreters = [sys.executable]
        if Path("/usr/bin/python3").exists():
            interpreters.append("/usr/bin/python3")

        for py in interpreters:
            with self.subTest(python=py):
                res = run_python(
                    py, "--links", "--anchors", "--exclude", "notes.md"
                )
                self.assertEqual(res.returncode, 0, res.stderr + res.stdout)
                self.assertNotIn("Traceback", res.stderr)

                broken = run_python(py, "--links", "--anchors")
                self.assertEqual(broken.returncode, 1, broken.stderr + broken.stdout)
                self.assertIn("notes.md:3", broken.stderr)

                self.config.write_text("links: true\n", encoding="utf-8")
                no_yaml = run_python(py, "--config", str(self.config))
                if no_yaml.returncode == 2:
                    self.assertIn("PyYAML", no_yaml.stderr)
                    self.assertNotIn("Traceback", no_yaml.stderr)

        self.put("README.md", "[私有](.tmp/agents/draft.md) [断锚](docs/guide.md#不存在)")
        for py in interpreters:
            with self.subTest(private_and_anchor=py):
                res = run_python(
                    py, "--links", "--anchors", "--exclude", "notes.md"
                )
                self.assertEqual(res.returncode, 1, res.stderr + res.stdout)
                self.assertIn("自留地", res.stderr)
                self.assertIn("锚点不存在", res.stderr)


if __name__ == "__main__":
    unittest.main()
