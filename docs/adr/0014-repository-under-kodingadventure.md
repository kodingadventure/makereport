# Repository under kodingadventure

The project was called goweasy when this was written; see [ADR 0022](./0022-rename-to-makereport.md).

The goweasy module and repository move to `github.com/kodingadventure/goweasy`. The public history starts from a single import commit.

`github.com/budiadiono/goweasy` is frozen. It keeps the `v0.1.x` tags for existing users.

Users of the old path change their import path to the new one. The first release at the new path is `v0.2.0`; the `v0.1.x` numbers are not reused at the new path.

## Considered Options

- **Stay under the personal account**: rejected. The owner's open source projects are collected in one organization, together with skeleton-skills.

## Consequences

Every import of `github.com/budiadiono/goweasy` must be rewritten once. The frozen repository stays available to its existing users, who have access to it, so their old tags keep resolving. It receives no new releases.
