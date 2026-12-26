"""检查测试集本身，不对智能体的工作质量评分。"""

from pathlib import Path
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
                self.assertIn(str(run.SKILL), one)
                self.assertNotIn("doc-governance", two)
                self.assertEqual(one.splitlines()[-1], two.splitlines()[-1])
                if second.startswith("trigger-"):
                    self.assertNotIn("技能", two)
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


if __name__ == "__main__":
    unittest.main()
