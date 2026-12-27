import { useEffect, useState } from "react";
import { buildSchemaMap } from "../components/schema-utils";
import { useLabels } from "../i18n/labels";
import type { SchemaNode } from "../types";
import { apiErrorMessage } from "../utils/api-errors";

const EMPTY_SCHEMA_MAP: Record<string, SchemaNode> = {};

interface SchemaResult {
  type: string;
  schemaMap: Record<string, SchemaNode>;
  failure: { cause: unknown } | null;
}

// Schema of the selected data source, flattened for field completion and the
// field list, plus the message to show when it cannot be read. A result is only
// returned for the data source it was read from.
export function useSchemaMap(
  dataSourceType: string | null,
  discoverSchema: (_type: string) => Promise<SchemaNode[]>,
) {
  const { t } = useLabels();
  const [result, setResult] = useState<SchemaResult | null>(null);

  useEffect(() => {
    if (!dataSourceType) return;
    let superseded = false;
    const store = (schemaMap: SchemaResult["schemaMap"], failure: SchemaResult["failure"]) => {
      if (!superseded) setResult({ type: dataSourceType, schemaMap, failure });
    };
    discoverSchema(dataSourceType)
      .then((tree) => store(buildSchemaMap(tree), null))
      .catch((cause: unknown) => store(EMPTY_SCHEMA_MAP, { cause }));
    return () => {
      superseded = true;
    };
  }, [dataSourceType, discoverSchema]);

  const current = result && result.type === dataSourceType ? result : null;
  const error = current?.failure
    ? t("errors.loadFields", {
        detail: apiErrorMessage(current.failure.cause, t, "errors.loadDataSources"),
      })
    : null;

  return { schemaMap: current?.schemaMap ?? EMPTY_SCHEMA_MAP, error };
}
