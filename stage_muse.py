"""Stage the local Muse bundle with absolute paths outside the current project."""
import json
from pathlib import Path
import shutil
import sys
import os
import subprocess
import tempfile

root = Path(__file__).resolve().parent
dest = Path(sys.argv[1]).resolve() if len(sys.argv)==2 else Path.home()/".config/tinypowers"
dest.mkdir(parents=True,exist_ok=True)
manifest = dest/".muse-plugin"
manifest.mkdir(exist_ok=True)
src = root/"adapters/muse"
data = json.loads((src/"plugin.json").read_text())
data["capabilities"]["hooks"][0]["command"] = [sys.executable,"-I",str(dest/"hook.py")]
shutil.copytree(root/"skills",dest/"skills",dirs_exist_ok=True)
shutil.copy2(root/"tinypowers.py",dest)
shutil.copy2(src/"hook.py",dest)
if shutil.which("go") and os.environ.get("TINYPOWERS_PYTHON_ONLY")!="1":
    exe = dest/("route.exe" if os.name=="nt" else "route")
    env = dict(os.environ, CGO_ENABLED="0", GOTOOLCHAIN="local", GOPROXY="off", GOTMPDIR=tempfile.gettempdir())
    subprocess.run(["go","build","-trimpath","-ldflags=-s -w","-o",str(exe),"hook.go"],
                   cwd=src,env=env,check=True)
    data["capabilities"]["hooks"][0]["command"] = [str(exe),sys.executable]
(manifest/"plugin.json").write_text(json.dumps(data,indent=2)+"\n")
print(dest)
