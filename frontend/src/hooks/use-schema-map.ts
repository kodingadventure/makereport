import { useEffect, useState } from "react";
import { buildSchemaMap } from "../components/schema-utils";
import type { SchemaNode } from "../types";

const EMPTY_SCHEMA_MAP: Record<string, SchemaNode> = {};

// Schema of the selected data source, flattened for field completion and the
// field list. Empty while no data source is selected.
export function useSchemaMap(
  dataSourceType: string | null,
  discoverSchema: (_type: string) => Promise<SchemaNode[]>,
) {
  const [discovered, setDiscovered] = useState<Record<string, SchemaNode>>(EMPTY_SCHEMA_MAP);

  useEffect(() => {
    if (!dataSourceType) return;
    discoverSchema(dataSourceType)
      .then((tree) => setDiscovered(buildSchemaMap(tree)))
      .catch(() => {});
  }, [dataSourceType, discoverSchema]);

  return dataSourceType ? discovered : EMPTY_SCHEMA_MAP;
}
