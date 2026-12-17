"""Stage the local Muse bundle with absolute paths outside the current project."""
import json
from pathlib import Path
import shutil
import sys

root = Path(__file__).resolve().parent
dest = Path.home()/".config/tinypowers"
dest.mkdir(parents=True,exist_ok=True)
manifest = dest/".muse-plugin"
manifest.mkdir(exist_ok=True)
src = root/"adapters/muse"
data = json.loads((src/"plugin.json").read_text())
data["capabilities"]["hooks"][0]["command"] = [sys.executable,"-I",str(dest/"hook.py")]
shutil.copytree(root/"skills",dest/"skills",dirs_exist_ok=True)
shutil.copy2(root/"tinypowers.py",dest)
shutil.copy2(src/"hook.py",dest)
(manifest/"plugin.json").write_text(json.dumps(data,indent=2)+"\n")
print(dest)
