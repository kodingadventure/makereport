export const SCOPE_SELECTOR = "[data-makereport-designer]";

/**
 * Transform for postcss-prefix-selector that puts the scope on a selector
 * exactly once.
 *
 * :root/html/body/:host carry Mantine's CSS custom properties and base resets —
 * they become the scope selector itself (not a descendant combinator) so both
 * the widget's light-DOM root div and the body-appended Portal container (both
 * carrying the data-makereport-designer attribute — see widget-entry.tsx)
 * receive the variables/resets. See
 * docs/adr/0009-designer-light-dom-custom-element.md.
 *
 * postcss visits a rule again after another plugin changes it, and
 * `light-dark()` makes postcss-preset-mantine split rules after they are
 * scoped: `[scope] .a` comes back as is, and as `[scheme=dark] [scope] .a`.
 * The scope goes back to the front in both, because the element with the
 * color scheme is inside the outer scope element, not around it.
 */
export function scopeSelector(prefix: string, selector: string): string {
  if (selector === prefix || /^(:root|html|body|:host)\b/.test(selector)) return prefix;
  return `${prefix} ${selector.replaceAll(`${prefix} `, "")}`;
}
