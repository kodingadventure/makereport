# Storage errors separate not-found, failure and slug conflict

The API used to answer 404 for every error from `Storage.Get`/`GetBySlug`, and the slug check treated any `GetBySlug` error as "slug is free". A database outage therefore looked like "Template not found", and a slug could be saved twice while the store was failing. A Storage written by a host could not say "this slug is taken" at all, so the race between the API's slug check and the write stayed open.

We decided on a strict contract. `Get`, `GetBySlug`, `Update` and `Delete` wrap `ErrNotFound` for an unknown id or slug (404 `template-not-found`); `Create` and `Update` may wrap the new `ErrSlugInUse` when a non-empty slug belongs to another template (409 `slug-in-use`); every other error is a failure (500 `internal-error`, logged), including during the slug check and render-by-slug. The API sets `CreatedAt`/`UpdatedAt`; a Storage stores them as given. The API's own slug check stays as a fast path; the storage's `ErrSlugInUse` is what closes the race.

## Consequences

This changes behaviour for existing Storage implementations: one that returns a plain error for an unknown id now produces 500 instead of 404. It was made before the first public release, when breaking consumers was still cheap. `AssetStorage.Get` is not part of this contract.
