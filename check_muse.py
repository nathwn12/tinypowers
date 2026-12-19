"""Compare a freshly staged Muse hook with the reference router, including preview fallback."""
from pathlib import Path
import json
import os
import subprocess
import sys
import tempfile
from tinypowers import RULES, route

root = Path(__file__).resolve().parent
cases = [v[1] for v in RULES.values()] + ["tinypowers "+mode for mode in RULES]
cases += [
    "I have a plan document which needs to be executed. Use the selected Tinypowers skill.",
    "Fix a failed assertion. No delegation.", "Translate the word review.",
    "Review the change.\nBug in this design", "Write a birthday greeting.",
    "The plan document needs to be executed.", "skip tinypowers fix it",
    "There are multiple steps involved. Implement the change.",
    "Investigate several independent issues.", "Add 32 to 7.",
    "What is a cache?", "Use worktrees", "Fix a Unicode crash in caf\u00e9.py",
]
from test_routes import INTENT_CASES
cases += ["Fix a failing test. No other tools, files or delegation."]
cases += list(INTENT_CASES) + ["tinypowers checklist "+v[1] for v in RULES.values()]
with tempfile.TemporaryDirectory() as tmp:
    dest = Path(tmp)/"plugin"
    subprocess.run([sys.executable,root/"stage_muse.py",dest],check=True)
    manifest=json.loads((dest/".muse-plugin/plugin.json").read_text())
    cmd=manifest["capabilities"]["hooks"][0]["command"]
    def run(task):
        data=json.dumps(dict(prompt=task,cwd=tmp)).encode()
        result=subprocess.check_output(cmd,input=data,cwd=tmp,timeout=4)
        return json.loads(result)["hookSpecificOutput"]["additionalContext"]
    for task in cases:
        assert run(task)==route(task),task
    assert not run("[tinypowers/debug] fix the test")
    def check_workers():
        for policy in ("Review only. Do not mutate anything.", "Only edit assigned files within your workspace."):
            prefix = ("You are a single Muse worker managed by Controller. Do not delegate. "
                      + policy + " Report evidence and limitations.\r\n")
            for task in ["you aware you have tinypowers?", "would there be any way to make it easier? check the source code.",
                         "please use tinypowers debug", "tinypowers checklist brainstorming", "review the code"]:
                assert run(prefix+task)==route(task),task
            assert not run(prefix+"delegate tests")
            assert not run(prefix+"implement with agents")
    check_workers()
    # The compiled hook consumes the staged cards.json verbatim; without it
    # the hook stays silent instead of inventing a hint.
    cards=dest/"cards.json"
    cards.rename(cards.with_suffix(".missing"))
    assert not run("brainstorming")
    (Path(tmp)/"demo.py").write_text("x = 731")
    assert "731" not in run("fix demo.py")
    (dest/"preview-roots.txt").write_text(tmp,encoding="utf8")
    assert "731" in run("fix demo.py")
    cards.with_suffix(".missing").rename(cards)
    # Preview fallback must fail open to compiled routing, not crash, when
    # the configured interpreter cannot run.
    broken=[cmd[0],str(Path(tmp)/"missing-python.exe")]
    result=subprocess.run(broken,input=json.dumps(dict(prompt="fix demo.py",cwd=tmp)).encode(),cwd=tmp,timeout=4,capture_output=True)
    assert result.returncode==0,result.stderr.decode("utf8","replace")[-500:]
    assert json.loads(result.stdout)["hookSpecificOutput"]["additionalContext"]==route("fix demo.py")
    check_workers()
    assert "731" not in run("fix ../demo.py")
    print("Verified",len(cases),"routes, duplicate suppression and preview controls using",Path(cmd[0]).name)

# A separate, disposable checkout proves that edits affect the dev hook only.
import shutil
with tempfile.TemporaryDirectory() as tmp:
    base=Path(tmp)
    checkout=base/"source"
    dev=base/"dev"
    for directory in ("skills","adapters/muse"):
        shutil.copytree(root/directory,checkout/directory)
    for filename in ("stage_muse.py","tinypowers.py"):
        shutil.copyfile(root/filename,checkout/filename)
    subprocess.run([sys.executable,checkout/"stage_muse.py","--dev",dev],check=True)
    cmd=json.loads((dev/".muse-plugin/plugin.json").read_text())["capabilities"]["hooks"][0]["command"]
    assert run("fix a bug")==route("fix a bug")
    manual=checkout/"skills/systematic-debugging/SKILL.md"
    manual.write_bytes(manual.read_bytes().replace(b"Reproduce the failure.",b"DEV-RELOAD."))
    assert "DEV-RELOAD." in run("fix a bug")
    assert b"DEV-RELOAD." not in (dev/"skills/systematic-debugging/SKILL.md").read_bytes()
    print("Live dev procedure reload passed")
