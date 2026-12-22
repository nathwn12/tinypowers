#!/usr/bin/env python3
"""Check tinypowers skills preserve upstream superpowers bodies losslessly.

Usage: python check_lossless.py <upstream_dir> [tinypowers_root]
Stdlib only. See repo task spec for the exact extraction rules.

A body line counts as preserved when it appears in order in the
SKILL.md body below the detailed-workflow marker, or verbatim in
another .md file inside the same skill directory ("relocated" —
reported explicitly, never silent). Relocation exists because
test_routes caps every manual at 20000 bytes while upstream's two
largest manuals plus the Tinypowers head exceed that cap.
"""
import sys
from pathlib import Path

DEFAULT_UPSTREAM = Path(r"Q:\PROJECTS\REF\ai\obra\superpowers")
MARKER = "<!-- detailed workflow -->"
SKIP_DIRS = {"__pycache__"}
MAX_REPORT_PER_SKILL = 20

# Intentional rewrites: {(skill_name, upstream_line): reason}
# Only verified single-line superpowers: -> tinypowers: prefix swaps:
# each upstream line below has its tinypowers:-prefixed twin in the
# tinypowers body. Whole missing sections are NOT allowlisted.
ALLOWLIST = {
    # superpowers: -> tinypowers: prefix swap
    ("brainstorming", "4. Invoke the superpowers:writing-plans skill."): "prefix swap",
    ("brainstorming", "superpowers:writing-plans and no other skill."): "prefix swap",
    # superpowers: -> tinypowers: prefix swap
    ("executing-plans", "- You have a plan from superpowers:writing-plans and your human partner"): "prefix swap",
    ("executing-plans", "  superpowers:subagent-driven-development."): "prefix swap",
    ("executing-plans", "Prefer superpowers:subagent-driven-development when your human partner"): "prefix swap",
    ("executing-plans", '    "Use superpowers:finishing-a-development-branch" [shape=box style=filled fillcolor=lightgreen];'): "prefix swap",
    ("executing-plans", "    \"Final review clean: delete this plan's workspace\" -> \"Use superpowers:finishing-a-development-branch\";"): "prefix swap",
    ("executing-plans", "superpowers:using-git-worktrees to create one or verify the existing one."): "prefix swap",
    ("executing-plans", "any file (a worktree via superpowers:using-git-worktrees, or at least"): "prefix swap",
    ("executing-plans", "The workspace and ledger are shared with superpowers:subagent-driven-development"): "prefix swap",
    ("executing-plans", "**REQUIRED SUB-SKILL:** load superpowers:test-driven-development now,"): "prefix swap",
    ("executing-plans", "order under superpowers:test-driven-development, loaded at setup. A test"): "prefix swap",
    ("executing-plans", "- **The code is wrong.** Use superpowers:systematic-debugging. Find the"): "prefix swap",
    ("executing-plans", "**REQUIRED SUB-SKILL:** superpowers:verification-before-completion governs"): "prefix swap",
    ("executing-plans", "superpowers:requesting-code-review's"): "prefix swap",
    ("executing-plans", "Use superpowers:finishing-a-development-branch."): "prefix swap",
    # superpowers: -> tinypowers: prefix swap
    ("requesting-code-review", "**Executing a plan?** superpowers:subagent-driven-development reviews each task with its own task reviewer, and both it and superpowers:executing-plans end with one whole-branch review using [code-reviewer.md](code-reviewer.md). Follow their review steps; don't add a review of your own after each task."): "prefix swap",
    # superpowers: -> tinypowers: prefix swap
    ("subagent-driven-development", '    "Use superpowers:finishing-a-development-branch" [shape=box style=filled fillcolor=lightgreen];'): "prefix swap",
    ("subagent-driven-development", "    \"Final review clean: delete this plan's workspace\" -> \"Use superpowers:finishing-a-development-branch\";"): "prefix swap",
    ("subagent-driven-development", "superpowers:using-git-worktrees to create one or verify the existing one."): "prefix swap",
    # superpowers: -> tinypowers: prefix swap
    ("systematic-debugging", "   - Use the `superpowers:test-driven-development` skill for writing proper failing tests"): "prefix swap",
    ("systematic-debugging", "   - Use the `superpowers:verification-before-completion` skill before claiming success"): "prefix swap",
    # superpowers: -> tinypowers: prefix swap
    ("writing-plans", "**Context:** If working in an isolated worktree, it should have been created via the `superpowers:using-git-worktrees` skill at execution time."): "prefix swap",
    ("writing-plans", "> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking."): "prefix swap",
    ("writing-plans", "- **REQUIRED SUB-SKILL:** Use superpowers:subagent-driven-development"): "prefix swap",
    ("writing-plans", "- **REQUIRED SUB-SKILL:** Use superpowers:executing-plans"): "prefix swap",
    # superpowers: -> tinypowers: prefix swap
    ("writing-skills", "**REQUIRED BACKGROUND:** You MUST understand superpowers:test-driven-development before using this skill. That skill defines the fundamental RED-GREEN-REFACTOR cycle. This skill adapts TDD to documentation."): "prefix swap",
    ("writing-skills", "**REQUIRED BACKGROUND:** The superpowers:test-driven-development skill explains why this matters. Same principles apply to documentation."): "prefix swap",
}


def read_lines(path):
    return path.read_text(encoding="utf-8-sig", errors="replace").splitlines()


def split_frontmatter(lines):
    """Return (frontmatter_lines, body_lines) stripping first ---...--- block."""
    if lines and lines[0].strip() == "---":
        for i in range(1, len(lines)):
            if lines[i].strip() == "---":
                return lines[1:i], lines[i + 1:]
    return [], lines


def frontmatter_name(fm_lines):
    for line in fm_lines:
        s = line.strip()
        if s.startswith("name:"):
            val = s[len("name:"):].strip().strip('"').strip("'")
            return val
    return None


def normalize(line):
    return line.rstrip()


def tinypowers_body(body_lines):
    """Extract upstream-comparable body from tinypowers body lines."""
    for i, line in enumerate(body_lines):
        if MARKER in line:
            return body_lines[i + 1:]
    # No marker: drop ## Tinypowers / ## Quick checklist sections.
    out = []
    skipping = False
    for line in body_lines:
        stripped = line.strip()
        if stripped.startswith("## Tinypowers") or stripped.startswith("## Quick checklist"):
            skipping = True
            continue
        if skipping:
            if stripped.startswith("#") or MARKER in line:
                skipping = False
                # Fall through: heading/marker line itself is kept unless marker.
                if MARKER in line:
                    continue
            else:
                continue
        out.append(line)
    return out


def non_empty(lines):
    return [ln for ln in (normalize(x) for x in lines) if ln.strip() != ""]


def find_missing(up_lines, tiny_lines, skill):
    """Greedy in-order subsequence scan.

    Returns (missing, intentional, twins_verified). An allowlisted line
    counts as intentional only when its prefix-swapped tinypowers twin
    is actually present in the tinypowers body (verified, not assumed).
    """
    missing = []
    intentional = []
    twins_verified = 0
    tiny_set = set(tiny_lines)
    pos = 0
    n = len(tiny_lines)
    for up in up_lines:
        found = -1
        for j in range(pos, n):
            if tiny_lines[j] == up:
                found = j
                break
        if found >= 0:
            pos = found + 1
        elif (skill, up) in ALLOWLIST:
            twin = up.replace("superpowers:", "tinypowers:")
            if twin in tiny_set:
                intentional.append(up)
                twins_verified += 1
            else:
                missing.append(up)
        else:
            missing.append(up)
    return missing, intentional, twins_verified


# Explicit non-SKILL.md adaptations: {(skill, rel_path): {tinypowers_line: upstream_line}}
# The tinypowers line is mapped back to upstream before comparison, so
# any other difference in the file still fails. One entry exists: the
# Muse bootstrap sentence describes upstream's SessionStart injection,
# which tinypowers replaces with UserPromptSubmit routing.
NONSKILL_ADAPTED = {
    ("using-superpowers", "references/muse-tools.md"): {
        "Muse loads skills with `read_skill`: pass the skill's id or path as it appears in your skill catalog (or read its `SKILL.md` directly). Tinypowers supplies the selected procedure on UserPromptSubmit. Load the full skill for explicit requests and complex cases.": "Muse loads skills with `read_skill`: pass the skill's id or path as it appears in your skill catalog (or read its `SKILL.md` directly). The bootstrap (`using-superpowers`) is injected automatically at `SessionStart` via the plugin hook — you are already following it, do not re-load it.",
    },
}


def relocated_lines(tiny_dir, missing, skill_text=""):
    """Map each missing line found verbatim in another .md file of the
    same skill directory to every referencing file's relative path.

    A relocation counts only when SKILL.md points at the target file
    (its relative path appears in the SKILL.md text); lines hidden in
    unreferenced orphan files do not count as preserved.
    """
    located = {}
    if not tiny_dir.is_dir():
        return located
    wanted = set(missing)
    for rel in rel_files(tiny_dir):
        rp = rel.as_posix()
        if rp == "SKILL.md" or rel.suffix != ".md":
            continue
        if rp not in skill_text:
            continue
        for ln in read_lines(tiny_dir / rel):
            n = normalize(ln)
            if n in wanted:
                hits = located.setdefault(n, [])
                if rp not in hits:
                    hits.append(rp)
    return located


def rel_files(root):
    """All files under root, relative posix path, skipping __pycache__/.pyc."""
    out = []
    if not root.is_dir():
        return out
    for p in sorted(root.rglob("*")):
        if not p.is_file():
            continue
        rel = p.relative_to(root)
        if any(part in SKIP_DIRS for part in rel.parts):
            continue
        if p.suffix == ".pyc":
            continue
        out.append(rel)
    return out


def skills_dir(root):
    cand = root / "skills"
    return cand if cand.is_dir() else root


def main(argv):
    script_dir = Path(__file__).resolve().parent
    if len(argv) > 1:
        upstream_root = Path(argv[1])
    else:
        upstream_root = DEFAULT_UPSTREAM
        print("note: argv[1] omitted; using default upstream "
              f"{upstream_root} (explicit argv is preferred)")
    tiny_root = Path(argv[2]) if len(argv) > 2 else script_dir

    up_skills = skills_dir(upstream_root)
    tiny_skills = skills_dir(tiny_root)

    failures = []          # human-readable failure lines
    missing_by_skill = {}
    intentional_by_skill = {}
    relocated_by_skill = {}
    additions = []         # strings under "intentional additions"
    total_twins = 0        # allowlist twins verified present
    nonskill_checked = 0   # shared non-SKILL.md files content-compared

    up_names = []
    if up_skills.is_dir():
        up_names = sorted(d.name for d in up_skills.iterdir() if d.is_dir())
    else:
        failures.append(f"upstream skills dir not found: {up_skills}")

    tiny_names = []
    if tiny_skills.is_dir():
        tiny_names = sorted(d.name for d in tiny_skills.iterdir() if d.is_dir())
    else:
        failures.append(f"tinypowers skills dir not found: {tiny_skills}")

    # (d) tinypowers-only skill dirs
    for name in tiny_names:
        if name not in up_names:
            additions.append(f"skill: {name}")

    # (e) frontmatter name == dir name (tinypowers side, all skills)
    for name in tiny_names:
        p = tiny_skills / name / "SKILL.md"
        if not p.is_file():
            if name in up_names:
                failures.append(f"{name}: missing SKILL.md")
            continue
        fm, _ = split_frontmatter(read_lines(p))
        fm_name = frontmatter_name(fm)
        if fm_name != name:
            failures.append(
                f"{name}: frontmatter name={fm_name!r} != dir name {name!r}")

    # (a)+(b) per upstream skill
    for name in up_names:
        up_dir = up_skills / name
        tiny_dir = tiny_skills / name
        up_files = rel_files(up_dir)
        tiny_files = rel_files(tiny_dir) if tiny_dir.is_dir() else []

        # (d) tinypowers-only files inside upstream skill dirs
        up_set = set(up_files)
        for rel in tiny_files:
            if rel not in up_set:
                additions.append(f"file: {name}/{rel.as_posix()}")

        # (a) presence of every upstream file at same relative path
        for rel in up_files:
            if not (tiny_dir / rel).is_file():
                failures.append(f"{name}: missing file {rel.as_posix()}")

        # (a2) shared non-SKILL.md files: normalized content must match
        # (CRLF/LF-insensitive), with NONSKILL_ADAPTED lines mapped back.
        for rel in up_files:
            if rel.as_posix() == "SKILL.md":
                continue
            tiny_file = tiny_dir / rel
            if not tiny_file.is_file():
                continue  # already reported missing above
            up_text = read_lines(up_dir / rel)
            tiny_text = read_lines(tiny_file)
            adapted = NONSKILL_ADAPTED.get((name, rel.as_posix()))
            if adapted:
                tiny_text = [adapted.get(ln, ln) for ln in tiny_text]
            nonskill_checked += 1
            if [normalize(x) for x in up_text] != [normalize(x) for x in tiny_text]:
                failures.append(
                    f"{name}: non-SKILL content differs: {rel.as_posix()}")

        # (b) body preservation for SKILL.md
        up_skill = up_dir / "SKILL.md"
        tiny_skill = tiny_dir / "SKILL.md"
        if up_skill.is_file() and tiny_skill.is_file():
            _, up_body = split_frontmatter(read_lines(up_skill))
            _, tiny_body_raw = split_frontmatter(read_lines(tiny_skill))
            up_lines = non_empty(up_body)
            tiny_lines = non_empty(tinypowers_body(tiny_body_raw))
            missing, intentional, twins = find_missing(up_lines, tiny_lines, name)
            total_twins += twins
            if missing:
                skill_text = "\n".join(read_lines(tiny_skill))
                located = relocated_lines(tiny_dir, missing, skill_text)
                if located:
                    relocated_by_skill[name] = [
                        (ln, located[ln]) for ln in missing if ln in located]
                    missing = [ln for ln in missing if ln not in located]
            if missing:
                missing_by_skill[name] = missing
            if intentional:
                intentional_by_skill[name] = intentional

    # Report missing body lines per skill (first N)
    for name in sorted(missing_by_skill):
        ms = missing_by_skill[name]
        failures.append(
            f"{name}: {len(ms)} missing body line(s); first {min(len(ms), MAX_REPORT_PER_SKILL)}:")
        for ln in ms[:MAX_REPORT_PER_SKILL]:
            failures.append(f"  missing[{name}]: {ln}")

    print(f"upstream: {upstream_root}")
    print(f"tinypowers: {tiny_root}")
    print(f"skills checked: {len(up_names)}")

    print("\nintentional additions:")
    if additions:
        for a in additions:
            print(f"  {a}")
    else:
        print("  (none)")

    print(f"\nintentional rewrites (allowlist entries: {len(ALLOWLIST)}):")
    total_intentional = 0
    if intentional_by_skill:
        for name in sorted(intentional_by_skill):
            for ln in intentional_by_skill[name]:
                total_intentional += 1
                reason = ALLOWLIST.get((name, ln), "")
                print(f"  intentional rewrite[{name}]: {ln} -- {reason}")
    else:
        print("  (none in upstream bodies)")
    print(f"intentional rewrite lines matched: {total_intentional}")
    print(f"allowlist twins verified: {total_twins}")

    total_relocated = sum(len(v) for v in relocated_by_skill.values())
    print("\nintentional relocations (verbatim in skill-dir files):")
    if relocated_by_skill:
        for name in sorted(relocated_by_skill):
            for ln, rels in relocated_by_skill[name]:
                extra = f" (+{len(rels) - 1} more: {', '.join(rels[1:])})" if len(rels) > 1 else ""
                print(f"  relocated[{name}]: {ln} -> {rels[0]}{extra}")
    else:
        print("  (none)")
    print(f"relocated lines matched: {total_relocated}")

    if failures:
        print("\nFAILURES:")
        for f in failures:
            print(f)
        print(f"\nsummary: skills_checked={len(up_names)} "
              f"additions={len(additions)} allowlist={len(ALLOWLIST)} "
              f"twins={total_twins} nonskill={nonskill_checked} "
              f"relocated={total_relocated} failures={len(failures)}")
        print("FAIL")
        return 1

    print(f"\nsummary: skills_checked={len(up_names)} "
          f"additions={len(additions)} allowlist={len(ALLOWLIST)} "
          f"twins={total_twins} nonskill={nonskill_checked} "
          f"relocated={total_relocated} failures=0")
    print("PASS")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
