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
    "What is a cache?", "Use worktrees", "Fix a Unicode crash in café.py",
]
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
    (Path(tmp)/"demo.py").write_text("x = 731")
    assert "731" not in run("fix demo.py")
    (dest/"preview-roots.txt").write_text(tmp,encoding="utf8")
    assert "731" in run("fix demo.py")
    assert "731" not in run("fix ../demo.py")
    print("Verified",len(cases),"routes, duplicate suppression and preview controls using",Path(cmd[0]).name)
