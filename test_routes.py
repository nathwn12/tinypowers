import unittest
from unittest.mock import patch
from tinypowers import route

INTENT_CASES = {
    'speed up startup': 'speed',
    'reduce token cost': 'speed',
    'reduce CPU usage': 'speed',
    'reduce shipping costs': None,
    'no subagents. solve independent issues': None,
    'No subagents. Fix independent bugs': 'debug',
    'Fix independent bugs without delegation': 'debug',
    'Implement with agents. Do not delegate.': 'build',
    'fix failing tests ' + 'x'*8200 + ' skip tinypowers': None,
    'you aware you have tinypowers?': None,
    'Would there be any way to make it easier to use? You may recon/check the source code.': None,
    'Do you have tinypowers?': None,
    'What is systematic-debugging?': None,
    'What does tinypowers do?': None,
    'How can we make testing faster?': None,
    'add': None,
    'check': None,
    'make': None,
    'the tinypowers library': None,
    'please use tinypowers debug': 'debug',
    'Please invoke tinypowers build': 'build',
    'Explain the bug then fix it': 'debug',
    'Can you add pagination?': 'build',
    'Check the source code': 'review',
    'check output': 'verify',
    'tinypowers checklist brainstorming': 'design'}

class Routing(unittest.TestCase):
    def test_intent_evidence(self):
        from tinypowers import select
        for task, expected in INTENT_CASES.items():
            evidence = {}
            self.assertEqual(select(task,evidence=evidence),expected,task)
            self.assertTrue(evidence["rule"])
            if not expected:
                self.assertFalse(route(task,work=True) if evidence["rule"]!="no-match" else route(task))

    def test_checklists(self):
        from tinypowers import BY_NAME, procedure
        for name in BY_NAME:
            card = procedure(name,level="checklist")
            self.assertTrue(150 < len(card) <= 800, name)
            self.assertIn(card,route("tinypowers checklist "+name))
            self.assertNotIn(card,route(name))
            self.assertIn(card,procedure(name,full=True))


    def test_modes(self):
        for task, mode in [
            ("audit broken code","review"), ("fix failing tests","debug"),
            ("make it faster","speed"), ("design a feature","design"),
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

    def test_all_native_skills_and_reference_files(self):
        from tinypowers import SKILLS, BY_NAME, procedure
        import json
        names={p.parent.name for p in SKILLS.glob("*/SKILL.md")}
        self.assertEqual(names,set(BY_NAME))
        self.assertEqual(len(names),17)
        for name in names:
            manual=procedure(name, full=True)
            self.assertIn("name: "+name,manual)
            self.assertIn(procedure(name),route(name))
            self.assertIn("<!-- detailed workflow -->",manual)
            self.assertGreater(len(manual),600)
            self.assertLess(len(manual.encode()),20000)
        for path in ["systematic-debugging/root-cause-tracing.md",
                     "subagent-driven-development/scripts/task-brief",
                     "brainstorming/scripts/server.cjs",
                     "diagnosing-superpowers/templates/report.md"]:
            self.assertTrue((SKILLS/path).is_file())
        for manifest in [".muse-plugin/plugin.json","adapters/muse/plugin.json"]:
            p=SKILLS.parent/manifest
            if p.exists():
                items=json.loads(p.read_text())["capabilities"]["skills"]
                self.assertEqual({x["id"] for x in items},names)
                for item in items:
                    self.assertTrue((SKILLS.parent/item["path"]).is_file())

    def test_live_skill_content(self):
        from tinypowers import SKILLS
        from pathlib import Path
        import tempfile
        with tempfile.TemporaryDirectory() as tmp:
            name="systematic-debugging"
            p=Path(tmp)/name/"SKILL.md"
            p.parent.mkdir()
            original=(SKILLS/name/"SKILL.md").read_text(encoding="utf8")
            with patch("tinypowers.SKILLS",Path(tmp)):
                for marker in ["first-version","changed-version"]:
                    p.write_text(original.replace("Reproduce the failure.",marker),encoding="utf8")
                    self.assertIn(marker,route("fix this bug"))

    def test_negative_lists(self):
        for restriction in ("No other tools, files or delegation.", "No edits, shell, or subagents.",
                            "Without file changes or delegation", "No tools and no delegation"):
            self.assertIn("/debug]", route("Fix a failing test. "+restriction))
        self.assertIn("/orchestrate]", route("No edits. Delegate tests."))

    def test_negated_delegation(self):
        self.assertIn("/debug]",route("Fix the failing test. Read only the systematic debugging skill. No file changes or delegation."))
        for suffix in ["no delegation", "do not delegate", "no file changes or delegation", "without delegating"]:
            self.assertIn("/debug]",route("Fix the failing test. "+suffix))
        self.assertIn("/orchestrate]",route("delegate tests"))

    def test_action_and_background(self):
        for mode, task in [("build","Implement the following feature."),
                           ("plan","Write a plan for this issue."),
                           ("debug","Fix this issue."),
                           ("verify","Verify the reported resolution."),
                           ("review","Review this diff.")]:
            self.assertIn("/"+mode+"]",route(task+"\nA test failed after the design review."))
        for prompt in ["Write a birthday greeting.", "Add 7 and 9.", "Translate the word review into Chinese."]:
            self.assertEqual(route(prompt),"")

    def test_software_requests_with_unrelated_vocabulary(self):
        self.assertIn("/build]",route("Add 2 tests for the birthday field"))
        self.assertIn("/debug]",route("Fix a broken recipe parser"))

    def test_implicit_intent(self):
        cases = [("orchestrate","There are several unrelated failures. Can you investigate?"),
                 ("execute","There is a plan document that needs to be executed."),
                 ("plan","This change involves multiple steps across the database and web app.")]
        for mode,task in cases:
            self.assertIn("/"+mode+"]",route(task))

    def test_generated_cards_match_procedures(self):
        # Both adapters consume generated cards verbatim instead of
        # re-parsing SKILL.md, so the files must match procedure() exactly.
        from tinypowers import BY_NAME, procedure, SKILLS
        import json
        generated = {}
        for adapter in ("muse", "opencode"):
            path = SKILLS.parent / "adapters" / adapter / "cards.json"
            self.assertTrue(path.is_file(), adapter)
            data = json.loads(path.read_text(encoding="utf8"))
            self.assertEqual(set(data), set(BY_NAME))
            for name in BY_NAME:
                self.assertEqual(data[name]["short"], procedure(name), f"{adapter}:{name}")
                self.assertEqual(data[name]["checklist"], procedure(name, level="checklist"), f"{adapter}:{name}")
            generated[adapter] = path.read_bytes()
        self.assertEqual(generated["muse"], generated["opencode"])

    def test_mention_is_not_command(self):
        task = "I have a plan document which needs to be executed. Use read_skill on the selected Tinypowers skill."
        self.assertIn("/execute]",route(task))
        self.assertIn("/skill]",route("Please use tinypowers skill"))
