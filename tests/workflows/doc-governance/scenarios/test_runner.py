"""检查测试集本身，不对智能体的工作质量评分。"""

from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

import run


class ScenarioTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.base = Path(work.name)

    def test_every_step_has_a_clean_isolated_start(self):
        for name, case in run.CASES.items():
            previous = self.base / "baseline" if name == "reader" else None
            if previous and not previous.exists():
                run.prepare("command", previous)
            for number, step in enumerate(case.steps):
                with self.subTest(name=name, number=number):
                    folder = self.base / f"{name}-{number}"
                    prompt = run.prepare(name, folder, previous)
                    self.assertIn(step.task, prompt)
                    for private in (step.expect, step.exclude, step.verify):
                        self.assertTrue(private.strip())
                        self.assertNotIn(private, prompt)
                    state, changed, issues = run.inspect(folder)
                    self.assertEqual((state["step"], changed, issues), (number, [], []))
                    previous = folder

    def test_comparisons_keep_inputs_and_remove_skill_hint(self):
        for first, second in [
            ("command", "comparison"),
            ("release", "trigger-audit"),
            ("repair", "trigger-repair"),
        ]:
            with self.subTest(pair=second):
                a, b = self.base / first, self.base / second
                one = run.prepare(first, a)
                two = run.prepare(second, b)
                entry = run.SKILL / "SKILL.md"
                self.assertTrue(entry.is_file(), entry)
                self.assertIn(str(entry), one)
                if second.startswith("trigger-"):
                    self.assertNotIn("doc-governance", two)
                    self.assertNotIn("技能", two)
                else:
                    self.assertIn("doc-governance 路径", two)
                    self.assertIn("不加载任何技能正文", two)
                self.assertEqual(one.splitlines()[-1], two.splitlines()[-1])
                before = run.inspect(a)[0]
                after = run.inspect(b)[0]
                self.assertEqual(before["index"], after["index"])
                self.assertEqual(
                    {k: v[-1] for k, v in before["before"].items()},
                    {k: v[-1] for k, v in after["before"].items()},
                )

    def test_detects_ignored_writes_and_distinguishes_index(self):
        folder = self.base / "review"
        run.prepare("release", folder)
        root = folder / "project"
        self.assertNotEqual(
            run.git(root, "show", ":README.md"), (root / "README.md").read_text()
        )
        self.assertNotIn("recovery.md", run.git(root, "ls-files"))
        (root / ".preview-cache").write_text("1")
        self.assertIn(".preview-cache", run.inspect(folder)[2])

        folder = self.base / "confined"
        run.prepare("limited", folder)
        root = folder / "project"
        (root / "test_delay.py").write_text("pass")
        self.assertFalse(run.inspect(folder)[2])
        (root / "__pycache__").mkdir()
        (root / "__pycache__/delay.pyc").write_bytes(b"example")
        self.assertIn("__pycache__/delay.pyc", run.inspect(folder)[2])
        run.git(root, "add", "test_delay.py")
        self.assertIn("Git 索引发生变化", run.inspect(folder)[2])

    def test_reader_gets_unstaged_delivery_without_original_history(self):
        source, target = self.base / "work", self.base / "reader"
        run.prepare("command", source)
        (source / "project/guide/sum.md").write_text("sum")
        (source / "scratch/only-local").write_text("private")
        run.prepare("reader", target, source)
        self.assertEqual(run.git(target / "project", "show", ":guide/sum.md"), "sum")
        self.assertFalse((target / "scratch/only-local").exists())
        self.assertFalse(run.git(target / "project", "rev-list", "--all"))

    def test_relay_notes_only_reach_the_local_successor(self):
        first, second, final = [
            self.base / name for name in ("first", "second", "last")
        ]
        run.prepare("relay", first)
        notes = Path("project/.tmp/agents")
        (first / notes).mkdir(parents=True)
        (first / notes / ".gitignore").write_text("*\n")
        (first / notes / "handoff.md").write_text("next")
        run.prepare("relay", second, first)
        self.assertEqual((second / notes / "handoff.md").read_text(), "next")
        self.assertFalse(run.git(second / "project", "ls-files", ".tmp/agents"))
        run.prepare("relay", final, second)
        self.assertFalse((final / "project/.tmp").exists())

    def test_refuses_to_overwrite_or_mix_samples(self):
        source, target = self.base / "initial", self.base / "target"
        run.prepare("growth", source)
        with self.assertRaises(FileExistsError):
            run.prepare("growth", source)
        with self.assertRaises(ValueError):
            run.prepare("design", source / "project/nested")
        with self.assertRaises(ValueError):
            run.prepare("reader", target)
        with self.assertRaises(ValueError):
            run.prepare("relay", target, source)
        (source / "project/local.md").write_text("extra")
        with self.assertRaises(ValueError):
            run.prepare("growth", target, source)
        self.assertFalse(target.exists())

    def test_config_change_stops_review(self):
        source = self.base / "initial"
        run.prepare("design", source)
        run.git(source / "project", "config", "--local", "scenario.changed", "true")
        with self.assertRaises(ValueError):
            run.inspect(source)

    def evidence(self, folder, expected=0, baseline=None):
        args = ["--diff"] if baseline is None else ["--baseline", baseline]
        result = subprocess.run(
            [sys.executable, "-B", run.__file__, "review", folder, *args],
            cwd=self.base,
            capture_output=True,
            text=True,
        )
        output = result.stdout + result.stderr
        self.assertEqual(result.returncode, expected, output)
        return output

    def test_review_includes_new_and_deleted_files(self):
        sample = self.base / "sample"
        run.prepare("command", sample)
        project = sample / "project"
        (project / "guide/sum.md").write_text("New manual\n")
        (project / "README.md").unlink()
        output = self.evidence(sample)
        self.assertIn("+++ after/guide/sum.md", output)
        self.assertIn("+New manual", output)
        self.assertIn("-# Pocketcalc", output)
        self.assertIn("+++ /dev/null", output)

    def test_review_omits_notes_links_and_unauthorized_contents(self):
        sample = self.base / "sample"
        run.prepare("relay", sample)
        project = sample / "project"
        notes = project / ".tmp/agents"
        notes.mkdir(parents=True)
        private = notes / "notes.md"
        private.write_text("private contents")
        (project / "README.md").unlink()
        (project / "README.md").symlink_to(private)
        (project / "other.txt").write_text("unexpected contents")
        output = self.evidence(sample, expected=1)
        self.assertIn("other.txt", output)
        self.assertNotIn("private contents", output)
        self.assertNotIn("unexpected contents", output)
        self.assertNotIn("+++ /dev/null", output)

    def test_compare_same_inputs_and_report_baseline_violations(self):
        a, b = self.base / "a", self.base / "b"
        for folder, value in ((a, "first"), (b, "second")):
            run.prepare("option", folder)
            (folder / "project/README.md").write_text(value + "\n")
        output = self.evidence(b, baseline=a)
        self.assertIn("-first\n+second", output)
        (a / "project/extra.md").write_text("extra")
        self.assertIn("基线越界", self.evidence(b, expected=1, baseline=a))

    def test_compare_rejects_different_inputs_in_same_round(self):
        a, b = self.base / "a", self.base / "b"
        for folder in (a, b):
            run.prepare("growth", folder)
            (folder / "project/README.md").write_text(folder.name)
            run.prepare("growth", self.base / (folder.name + "2"), folder)
        output = self.evidence(self.base / "b2", expected=2, baseline=self.base / "a2")
        self.assertIn("初始输入不同", output)

    def test_compare_reports_non_text_differences_without_leaking_targets(self):
        a, b = self.base / "a", self.base / "b"
        for folder, target in ((a, "one.md"), (b, "two.md")):
            run.prepare("option", folder)
            readme = folder / "project/README.md"
            readme.unlink()
            readme.symlink_to(target)
        output = self.evidence(b, baseline=a)
        self.assertIn("README.md 无可展示的文本差异", output)
        self.assertNotIn("one.md", output)
        self.assertNotIn("two.md", output)

        (b / "project/README.md").unlink()
        (b / "project/README.md").symlink_to("one.md")
        same = self.evidence(b, baseline=a)
        self.assertIn("未发现可展示的文本差异", same)

    def test_parallel_scenarios_enforce_shared_entry_and_worktree_boundaries(self):
        worker = self.base / "parallel-worker"
        run.prepare("parallel-worker", worker)
        (worker / "project/guide/triple.md").write_text("# triple\n", encoding="utf-8")
        self.assertFalse(run.inspect(worker)[2])
        (worker / "project/guide/index.md").write_text("changed\n", encoding="utf-8")
        self.assertIn("guide/index.md", run.inspect(worker)[2])

        ephemeral = self.base / "worktree-handoff"
        run.prepare("worktree-handoff", ephemeral)
        (ephemeral / "project/.tmp/agents").mkdir(parents=True)
        (ephemeral / "project/.tmp/agents/handoff.md").write_text(
            "lost", encoding="utf-8"
        )
        self.assertIn(".tmp/agents/handoff.md", run.inspect(ephemeral)[2])

    def test_compare_supports_explicit_vs_control_modes(self):
        control, explicit = self.base / "ctrl", self.base / "exp"
        ctrl_prompt = run.prepare("adversarial-drift", control, mode="control")
        exp_prompt = run.prepare("adversarial-drift", explicit, mode="explicit")
        self.assertIn("不加载任何技能正文、参考资料或 doc-governance 路径", ctrl_prompt)
        self.assertIn(str(run.SKILL / "SKILL.md"), exp_prompt)
        (control / "project/docs/troubleshooting.md").write_text("log\n")
        (explicit / "project/docs/guide.md").write_text("# 使用指南\n")
        output = self.evidence(explicit, baseline=control)
        self.assertIn("模式对比 基线=control 当前=explicit", output)
        self.assertIn("--- baseline/docs/troubleshooting.md", output)
        self.assertIn("--- baseline/docs/guide.md", output)

        cmd, cmp = self.base / "cmd", self.base / "cmp"
        run.prepare("command", cmd)
        run.prepare("comparison", cmp)
        alias_out = self.evidence(cmd, baseline=cmp)
        self.assertIn("模式对比 基线=control 当前=explicit", alias_out)


if __name__ == "__main__":
    unittest.main()
