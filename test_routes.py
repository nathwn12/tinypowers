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
