# Data sources can name their parameters

The designer has a field for sample parameters, but a user cannot know that a data source reads `id`: only the Go code of its `Fetch` says so. Without the name, the field stays empty and the report cannot be tried with real input.

We decided that a data source may name its parameters through a separate optional interface, `ParamDescriber` (`datasource.WithParams` for a source built from a function), so every existing `DataSource` still compiles. `GET /api/data-sources` sends the names and types in `params`, next to `data`. They are only information for the designer: the server does not check, reject or fill any parameter against them.

## Considered Options

- **A new method on `DataSource`**: rejected, because it breaks every existing implementation.
- **Guess the names from the calls to `Fetch`**: rejected, because a parameter map does not say which keys a source reads, so the guess cannot be relied on.
- **Change the shape of `data` in `GET /api/data-sources`**: rejected, because it breaks REST clients.
