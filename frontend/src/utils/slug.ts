// slugify derives a URL/identifier-safe slug from a free-form name:
// lowercase, spaces to hyphens, strip anything that isn't alphanumeric or a
// hyphen, and collapse runs of hyphens.
export function slugify(name: string): string {
  return name
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9\s-]/g, "")
    .replace(/[\s-]+/g, "-")
    .replace(/^-+|-+$/g, "");
}
