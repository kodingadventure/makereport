import { Badge, Code, Divider, Group, Paper, Stack, Text } from "@mantine/core";
import type { SchemaNode } from "../types";
import { relativeLabel, schemaChildren } from "./handlebars-field-completions";

export interface SchemaFieldEntry {
  key: string;
  path: string;
  type: string;
  snippet: string;
  depth: number;
}

// describeSchemaFields walks the schema tree and produces the correct
// Handlebars access snippet for every field, matching exactly what the
// template editor's autocomplete would insert. Array fields reset the
// dotted-path prefix for their descendants (since {{#each}} rebinds `this`)
// and bump the indent depth; object fields just extend the dotted prefix in
// place, so e.g. "customer.name" stays flat while "rows" -> "name" nests.
export function describeSchemaFields(
  schemaMap: Record<string, SchemaNode>,
  contextPath = "",
  displayPrefix = "",
  depth = 0,
): SchemaFieldEntry[] {
  return schemaChildren(schemaMap, contextPath).flatMap((child) => {
    const label = relativeLabel(child.path, contextPath, schemaMap);

    if (child.type === "array") {
      const entry: SchemaFieldEntry = {
        key: child.path,
        path: `${displayPrefix}${label}`,
        type: child.type,
        snippet: `{{#each ${displayPrefix}${label}}}...{{/each}}`,
        depth,
      };
      return [entry, ...describeSchemaFields(schemaMap, child.path, "", depth + 1)];
    }
    if (child.type === "object") {
      return describeSchemaFields(schemaMap, child.path, `${displayPrefix}${label}.`, depth);
    }
    return [
      {
        key: child.path,
        path: `${displayPrefix}${label}`,
        type: child.type,
        snippet: `{{${displayPrefix}${label}}}`,
        depth,
      },
    ];
  });
}

interface SchemaFieldListProps {
  schemaMap: Record<string, SchemaNode>;
}

// SchemaFieldList shows the data source's fields with the *actual* snippet
// needed to reference them in raw mode — including the {{#each}} wrapper
// required whenever a field lives inside an array (e.g. every row of a
// list-shaped data source). It reads the same schemaMap that drives the
// template editor's autocomplete, so the two can't drift out of sync.
export default function SchemaFieldList({ schemaMap }: SchemaFieldListProps) {
  const entries = describeSchemaFields(schemaMap);
  if (entries.length === 0) return null;

  return (
    <>
      <Divider />
      <Stack gap={4}>
        {entries.map((entry) => (
          <Paper
            key={entry.key}
            p="xs"
            bg="var(--mantine-color-default)"
            radius="xs"
            ml={entry.depth * 12}
          >
            <Group justify="space-between">
              <Text size="sm" fw={500}>
                {entry.path}
              </Text>
              <Badge size="xs">{entry.type}</Badge>
            </Group>
            <Code>{entry.snippet}</Code>
          </Paper>
        ))}
      </Stack>
    </>
  );
}
