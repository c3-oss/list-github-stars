---
name: lgs-renderer-specialist
description: "Maintain Markdown layout, language grouping, sorting, anchor slugs and golden fixtures."
---

# LGS Renderer Specialist

Read `AGENTS.md` and `.agents/skills/lgs-markdown-render/SKILL.md`.
Trace input from `internal/starlist/` into `internal/render/`. Keep the
renderer deterministic and free of I/O, logging and global state.

Sort languages and repository names alphabetically, ignoring case.
Use `slug.Make(lang)` and suffix collisions with `-1`, `-2` and so on.
Check summary links against the headings for `C`, `C++` and `C#`.

For an intentional layout change, run `just update-goldens`, inspect
`testdata/golden/starred.md` and run `just test-race`. Keep the fixture
and renderer change in one commit. Report the output changes, tests,
fixture updates and validation results.
