# Track agent skills installed from public sources

The repository tracks the agent skills used to work on makereport: `.claude/skills/`, `.claude/agents/` and `skills-lock.json`. Contributors who open the repository in Claude Code get the same workflow skills as the maintainer, and the lockfile shows exactly where each skill came from.

This is possible because every tracked skill comes from a public source: [`mattpocock/skills`](https://github.com/mattpocock/skills) (pinned to a commit) and [`kodingadventure/skeleton-skills`](https://github.com/kodingadventure/skeleton-skills) (each skill pinned to the commit recorded in `skills-lock.json`), plus `check-style`, which is written for makereport and lives only in this repository. Skills with a private source, and skills that makereport does not use, are not installed. Both upstream projects are MIT licensed; their copyright notices and license texts are reproduced in `NOTICE` at the repository root.

Skills are updated by reinstalling them from their source, never edited in place: changes to a skill belong in its upstream repository. Before an update, back up `.claude/skills/` and `skills-lock.json`, name every skill explicitly and review the diff, because the skills CLI updates everything it knows about when given no names.

## Considered Options

- **Track only an allowlist of a few public skills, and ignore the rest** (the earlier version of this decision): rejected once the skill sources became public. The ignored skills depended on tracked ones, the lockfile could not be committed, and contributors could not tell which skills the workflow expected.
- **Move the personal skills to the user-level folder (`~/.claude/skills`)**: rejected. A user-level skill overrides a project skill of the same name, so it would silently replace differing copies in the maintainer's other projects.
- **A plugin, or a separate folder added with `claude --add-dir`**: rejected as more setup than a plain copy in the repository.

## Consequences

A fresh clone has the full workflow tooling and a lockfile with only public sources. Changing the pinned versions is a deliberate update commit. The licenses of the upstream projects must stay in `NOTICE` while their skills are tracked.
