"""Stage the local Muse bundle with absolute paths outside the current project."""
import argparse
import json
from pathlib import Path
import shutil
import sys
import os
import subprocess
import tempfile

root = Path(__file__).resolve().parent
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("destination", nargs="?", type=Path)
parser.add_argument("--dev", action="store_true", help="Use live Python sources in a trusted checkout. Requires a separate destination.")
args = parser.parse_args()
default = Path.home()/".config/tinypowers"
dest = (args.destination or default).resolve()
if args.dev and (not args.destination or dest == default.resolve()):
    parser.error("--dev needs an explicit, separate staging directory")
if root == dest or root in dest.parents or dest in root.parents:
    parser.error("Keep the staging directory separate from the checkout")
dest.mkdir(parents=True,exist_ok=True)
manifest = dest/".muse-plugin"
manifest.mkdir(exist_ok=True)
src = root/"adapters/muse"
data = json.loads((src/"plugin.json").read_text())
data["capabilities"]["hooks"][0]["command"] = [sys.executable,"-I",str(dest/"hook.py")]
shutil.copytree(root/"skills",dest/"skills",dirs_exist_ok=True)
shutil.copy2(root/"tinypowers.py",dest)
shutil.copy2(src/"hook.py",dest)
shutil.copy2(src/"cards.json",dest)
if args.dev:
    data["capabilities"]["hooks"][0]["command"] = [sys.executable,"-I",str(src/"hook.py")]
elif shutil.which("go") and os.environ.get("TINYPOWERS_PYTHON_ONLY")!="1":
    exe = dest/("route.exe" if os.name=="nt" else "route")
    env = dict(os.environ, CGO_ENABLED="0", GOTOOLCHAIN="local", GOPROXY="off", GOTMPDIR=tempfile.gettempdir())
    subprocess.run(["go","build","-trimpath","-ldflags=-s -w","-o",str(exe),"hook.go"],
                   cwd=src,env=env,check=True)
    data["capabilities"]["hooks"][0]["command"] = [str(exe),sys.executable]
(manifest/"plugin.json").write_text(json.dumps(data,indent=2)+"\n")
print(dest)
