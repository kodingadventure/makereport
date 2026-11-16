import type { SchemaNode } from "../types";

// buildSchemaMap flattens a SchemaNode tree (as returned in
// TestDataSourceResponse.schemaTree) into a path -> node index, so any node
// can be looked up directly by its dotted path without re-walking the tree.
export function buildSchemaMap(schema: SchemaNode[]): Record<string, SchemaNode> {
  const map: Record<string, SchemaNode> = {};
  const walk = (nodes: SchemaNode[]) => {
    for (const node of nodes) {
      map[node.path] = node;
      if (node.children && node.children.length > 0) {
        walk(node.children);
      }
    }
  };
  walk(schema);
  return map;
}

// itemPrefixFor returns the path prefix under which a node's direct children
// live. Array items are addressed via the synthetic "[0]" segment (the
// convention used by InferSchema), object fields are addressed directly.
export function itemPrefixFor(node: SchemaNode): string {
  return node.type === "array" ? `${node.path}.[0].` : `${node.path}.`;
}

// resolveAbsolutePath walks a list of relative name segments (each-scope
// names, then any dotted path typed by the user) starting from the schema
// root, resolving each one against the schemaMap to produce the fully
// qualified schema path. Unknown segments fall back to a plain dotted join
// so lookups degrade gracefully instead of throwing.
export function resolveAbsolutePath(
  schemaMap: Record<string, SchemaNode>,
  segments: string[],
): string {
  let current = "";
  for (const segment of segments) {
    if (!segment) continue;
    if (current === "") {
      current = segment;
      continue;
    }
    const node = schemaMap[current];
    const prefix = node ? itemPrefixFor(node) : `${current}.`;
    current = prefix + segment;
  }
  return current;
}
