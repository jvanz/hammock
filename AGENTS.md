# THE GOLDEN RULE: Less is more.

Do not add code, text, or solve problems unless absolutely required or explicitly given permission.

Strive for DRY and conciseness without sacrificing clarity.

No cruft: whenever you restructure things, clean up what you touch.

No backwards compatibility: do not add wrappers, compatibilty layers, etc. Correct callers when changing signatures.

# Coding rules

 - Use `skill-creator` to author or improve skills
 - Validate changed skills: `python3 .agents/skills/skill-creator/scripts/validate_skill.py --hammock .agents/skills/<name>`
 - assume `sh` as the shell

# Commits

Write commit messages and pull request titles in the Conventional Commits format, for example `feat: add X` or `fix(scope): correct Y`. CI checks them with commitlint.
