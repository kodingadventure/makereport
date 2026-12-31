# Sample parameters are only used by the designer

A data source that needs parameters cannot show its fields or a preview in the designer without them. Storing example values with the template is risky: render by-slug uses the stored `dataSource.staticParams` when the caller sends no parameters (`resolveBySlug`), so an example kept there is also printed by a real application.

We decided to give the example values their own field, `ReportConfig.SampleParams` (`config.sampleParams`). The designer sends them over `staticParams` when it reads fields, previews and downloads a PDF. The server stores them and no render reads them.

## Considered Options

- **Keep them in `staticParams`**: rejected, because an application that forgets to send `invoiceId` would print the example document with no error.
- **A new field on `DataSourceConfig` or `Template`**: rejected, because a `Storage` that saves `config` as JSON needs no change when the field is on `ReportConfig`.
- **Keep them in the browser**: rejected, because they are lost on another computer.
