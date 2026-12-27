# Built-in styles stay on by default and can be turned off per template

makereport adds its own CSS to every rendered document: borders and bold centred headers on tables, and layout rules for `.row`, `.column`, `.section`, `.field`, `hr`, `p` and `span`. A host that writes its own CSS has to fight these rules with higher specificity, and nothing told it they existed.

We decided to keep them on by default, so existing templates render exactly as before, and to add a per-template switch (`LayoutConfig.DisableBuiltInStyles`, "Built-in styles" in the designer's page settings) that leaves them out. The switch only drops the styling groups. What makes a page work stays: the `@page` rules, base and document font CSS, registered font faces, the `.header`/`.footer`/`.continuation-notice-*` running elements, the `.page-number` element, and the page-break helpers. Those class names are not renamed or prefixed.

## Considered Options

- **Turn the built-in styles off for everyone**: rejected, because it would silently change how every existing template prints.
- **One global switch on `Engine`**: rejected, because templates in one app can differ, and the setting belongs with the template it styles.
- **Prefix the running-element classes (`.makereport-header`)**: rejected, because existing header/footer HTML depends on the current names.
