#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
MARKETPLACE="$REPO_ROOT/.agents/plugins/marketplace.json"

python3 - "$MARKETPLACE" "$REPO_ROOT" <<'PY'
import json
import sys
from pathlib import Path
from urllib.parse import urlsplit

marketplace_path = Path(sys.argv[1])
repo_root = Path(sys.argv[2])

if not marketplace_path.exists():
    raise AssertionError(".agents/plugins/marketplace.json must exist")

marketplace = json.loads(marketplace_path.read_text(encoding="utf-8"))

def assert_equal(actual, expected, label):
    if actual != expected:
        raise AssertionError(f"{label}: expected {expected!r}, got {actual!r}")

assert_equal(marketplace.get("name"), "tinypowers-dev", "marketplace name")
assert_equal(
    marketplace.get("interface", {}).get("displayName"),
    "Tinypowers Dev",
    "marketplace display name",
)

plugins = marketplace.get("plugins")
if not isinstance(plugins, list):
    raise AssertionError("plugins must be a list")

matching_plugins = [plugin for plugin in plugins if plugin.get("name") == "tinypowers"]
assert_equal(len(matching_plugins), 1, "tinypowers plugin entry count")

plugin = matching_plugins[0]
assert_equal(plugin.get("source"), {"source": "url", "url": "./"}, "plugin source")
assert_equal(
    plugin.get("policy"),
    {"installation": "AVAILABLE", "authentication": "ON_INSTALL"},
    "plugin policy",
)
assert_equal(plugin.get("category"), "Developer Tools", "plugin category")

plugin_manifest = repo_root / ".codex-plugin" / "plugin.json"
if not plugin_manifest.exists():
    raise AssertionError(".codex-plugin/plugin.json must exist")

manifest = json.loads(plugin_manifest.read_text(encoding="utf-8"))
assert_equal(manifest.get("name"), plugin.get("name"), "plugin manifest name")

interface = manifest.get("interface", {})
subtitle = interface.get("shortDescription")
if not isinstance(subtitle, str) or not 1 <= len(subtitle) <= 30:
    raise AssertionError("marketplace subtitle must contain 1 to 30 characters")
if "\n" in subtitle or "\r" in subtitle:
    raise AssertionError("marketplace subtitle must fit on one line")

support_url = urlsplit(interface.get("supportURL", ""))
if support_url.scheme != "https" or not support_url.hostname:
    raise AssertionError("marketplace support URL must be an HTTPS URL")

# Codex auto-discovers a plugin's hooks/hooks.json whenever the Codex manifest
# has no `hooks` field. That root file is the Claude Code SessionStart hook,
# it is tracked in this repo, and this marketplace installs the whole repo
# root (source url "./"), so the fallback would re-register the SessionStart
# hook on Codex. Declaring a manifest `hooks` entry overrides the default:
# Codex uses the manifest entries instead of hooks/hooks.json. Tinypowers
# points it at its own UserPromptSubmit routing hook (adapters/codex), which
# routes per prompt and never references the SessionStart bootstrap.
hooks_config = repo_root / "hooks" / "hooks.json"
if not hooks_config.exists():
    raise AssertionError("hooks/hooks.json must exist (Claude Code SessionStart hook)")

assert_equal(
    manifest.get("hooks"),
    "./adapters/codex/hooks.json",
    "Codex manifest must declare the tinypowers routing hooks to override hooks/hooks.json auto-discovery",
)
tinypowers_hooks = repo_root / "adapters" / "codex" / "hooks.json"
if not tinypowers_hooks.exists():
    raise AssertionError("adapters/codex/hooks.json must exist")
declared = json.loads(tinypowers_hooks.read_text(encoding="utf-8"))
events = declared.get("hooks", {})
if set(events) != {"UserPromptSubmit"}:
    raise AssertionError(f"tinypowers codex hooks must register only UserPromptSubmit, got {sorted(events)}")
if "session-start" in json.dumps(declared):
    raise AssertionError("tinypowers codex hooks must not reference the SessionStart bootstrap")

print("Codex marketplace manifest looks good")
PY
