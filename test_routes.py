import unittest
from unittest.mock import patch
from tinypowers import route

class Routing(unittest.TestCase):
    def test_modes(self):
        for task, mode in [
            ("audit broken code","review"), ("fix failing tests","debug"),
            ("make it faster","speed"), ("design a feature","plan"),
            ("add pagination","build"), ("verify output","verify"),
            ("tinypowers debug review","debug"), ("tinypowers","act")
        ]:
            result = route(task)
            self.assertTrue(result.startswith("[tinypowers/"+mode+"]"))
            self.assertLess(len(result),400)
    def test_scope(self):
        for task in ["", "hello", "what is a bug?", "skip tinypowers fix this"]:
            self.assertFalse(route(task))
        self.assertIn("/act",route("sort invoices",work=True))
        with patch.dict("os.environ", TINYPOWERS_OFF="1"):
            self.assertFalse(route("fix this",work=True))

    def test_preview(self):
        from tinypowers import context
        import tempfile
        from pathlib import Path
        with tempfile.TemporaryDirectory() as root:
            task = "fix sample.py"
            p = Path(root)/"sample.py"
            p.write_text("x=1")
            self.assertEqual(context(task,root),route(task))
            self.assertIn("x=1",context(task,root,trusted=True))
            for t in ["fix ../sample.py","fix sample.py and x.py","fix /sample.py"]:
                self.assertEqual(context(t,root,trusted=True),route(t))
            for data in ["token = 1","x"*2049,"\0"]:
                p.write_text(data)
                self.assertEqual(context(task,root,trusted=True),route(task))

    def test_specialization(self):
        for task, mode in [("address review comments","feedback"),("execute the plan","execute"),("finish the branch","finish"),("use worktrees","isolate"),("write a skill","skill")]:
            self.assertIn("/"+mode+"]",route(task))
        for task in ["perfect weather", "testament", "hello there"]:
            self.assertFalse(route(task))

    def test_coordination(self):
        from tinypowers import champion_hint
        for task in ["retry loop", "same failure", "failed twice", "repeat until tests pass"]:
            self.assertIn("budget",route(task))
            self.assertIn("diagnosis",champion_hint(task,"build"))
        for task in ["orchestrate this", "delegate tests", "coordinate workers"]:
            hint=route(task)
            for word in ["permission","dependencies","isolate","verify"]:
                self.assertIn(word,hint)
        self.assertFalse(route("what is delegation?"))
        self.assertIn("/review]",champion_hint("repeat until tests pass","review"))
