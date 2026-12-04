#!/usr/bin/env python3
"""Structural validation of a skill directory. Stdlib only.

Adapted from Anthropic's skill-creator (MIT):
https://github.com/anthropics/claude-plugins-official/tree/main/plugins/skill-creator
"""

import argparse
import re
import sys
from pathlib import Path

ALLOWED_KEYS = {"name", "description", "license", "allowed-tools", "metadata", "compatibility"}
ALLOWED_METADATA_KEYS = set()
HAMMOCK_METADATA_KEYS = {"hammock-level"}
LEVELS = ("essential", "recommended", "advanced")


def parse_frontmatter(text):
    """Return (top-level keys, metadata keys, error). Values are strings."""
    match = re.match(r"^---\n(.*?)\n---\s*(?:\n|$)", text, re.DOTALL)
    if not match:
        return None, None, "no valid YAML frontmatter block (--- ... ---)"
    frontmatter = {}
    metadata = {}
    section = frontmatter

    def colon_error(key, raw):
        # A plain scalar cannot contain ': ' — YAML reads it as a nested mapping.
        if len(raw) > 1 and raw[0] in "'\"" and raw[0] == raw[-1]:
            return None
        if ": " in raw:
            return (f"unquoted value for '{key}' contains ': ', which YAML reads as a nested mapping"
                    " — quote the value or rephrase it")
        return None

    for line in match.group(1).splitlines():
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        if line[0] in " \t":
            if section is metadata:
                key, _, value = line.strip().partition(":")
                raw = value.strip()
                err = colon_error(key.strip(), raw)
                if err:
                    return None, None, err
                metadata[key.strip()] = raw.strip("'\"")
            continue
        key, _, value = line.partition(":")
        key = key.strip()
        if key == "metadata":
            section = metadata
            continue
        section = frontmatter
        raw = value.strip()
        err = colon_error(key, raw)
        if err:
            return None, None, err
        value = raw.strip("'\"")
        if value:
            frontmatter[key] = value
    return frontmatter, metadata, None


def validate(skill_path, hammock=False):
    skill_path = Path(skill_path)
    skill_md = skill_path / "SKILL.md"
    if not skill_md.is_file():
        return False, f"SKILL.md not found in {skill_path}"

    text = skill_md.read_text()
    fm, metadata, err = parse_frontmatter(text)
    if fm is None:
        return False, err

    body = text.split("\n---\n", 1)[-1]

    extra = set(fm) - ALLOWED_KEYS
    if extra:
        return False, f"unexpected frontmatter keys: {', '.join(sorted(extra))}"
    if "name" not in fm:
        return False, "missing 'name' in frontmatter"
    if "description" not in fm:
        return False, "missing 'description' in frontmatter"

    name = fm["name"]
    if not re.match(r"^[a-z0-9]+(-[a-z0-9]+)*$", name):
        return False, f"name '{name}' should be kebab-case"
    if name != skill_path.name:
        return False, f"name '{name}' does not match directory name '{skill_path.name}'"

    description = fm["description"]
    if "<" in description or ">" in description:
        return False, "description must not contain angle brackets"
    if len(description) > 1024:
        return False, f"description too long ({len(description)} chars, max 1024)"

    extra = set(metadata) - ALLOWED_METADATA_KEYS - (HAMMOCK_METADATA_KEYS if hammock else set())
    if extra:
        return False, f"unexpected metadata keys: {', '.join(sorted(extra))}"
    level = metadata.get("hammock-level")
    if hammock and level is None:
        return False, "missing 'metadata.hammock-level' (skills in hammock need a level)"
    if level is not None and level not in LEVELS:
        return False, f"hammock-level '{level}' should be one of: {', '.join(LEVELS)}"

    if name.startswith("ensure-"):
        if not any(line.startswith("Invariant:") for line in body.splitlines()):
            return False, "missing a line starting 'Invariant:' in the body"
        sections = body.split("\n## ")
        check = next((s for s in sections if s.startswith("Check (read-only)")), None)
        if check is None:
            return False, "missing a '## Check (read-only)' section"
        last = [line for line in check.splitlines() if line.strip()][-1].strip()
        if not (last == "Apply fixes only after the user approves them."
                or last.endswith(" Apply fixes only after the user approves them.")):
            return False, "the '## Check (read-only)' section must end with: Apply fixes only after the user approves them."

    return True, "skill is valid"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("skill_directory")
    parser.add_argument("--hammock", action="store_true",
                        help="apply hammock project rules (metadata.hammock-level on ensure-* skills)")
    args = parser.parse_args()
    ok, message = validate(args.skill_directory, hammock=args.hammock)
    print(message)
    sys.exit(0 if ok else 1)
