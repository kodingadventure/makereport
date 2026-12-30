import { useEffect, useState } from "react";
import { buildSchemaMap } from "../components/schema-utils";
import { useLabels } from "../i18n/labels";
import type { SchemaNode } from "../types";
import { apiErrorMessage } from "../utils/api-errors";
import { contentKey } from "../utils/editor-snapshot";

const EMPTY_SCHEMA_MAP: Record<string, SchemaNode> = {};

interface SchemaResult {
  type: string;
  schemaMap: Record<string, SchemaNode>;
  failure: { cause: unknown } | null;
}

// Schema of the selected data source, flattened for field completion and the
// field list, plus the message to show when it cannot be read. A result is only
// returned for the data source it was read from. It is read again when the
// content of `params` changes, and the previous result stays until then.
export function useSchemaMap(
  dataSourceType: string | null,
  params: Record<string, unknown>,
  discoverSchema: (_type: string, _params: Record<string, unknown>) => Promise<SchemaNode[]>,
) {
  const { t } = useLabels();
  const [result, setResult] = useState<SchemaResult | null>(null);

  const paramsKey = contentKey(params);

  useEffect(() => {
    if (!dataSourceType) return;
    let superseded = false;
    const store = (schemaMap: SchemaResult["schemaMap"], failure: SchemaResult["failure"]) => {
      if (!superseded) setResult({ type: dataSourceType, schemaMap, failure });
    };
    discoverSchema(dataSourceType, JSON.parse(paramsKey) as Record<string, unknown>)
      .then((tree) => store(buildSchemaMap(tree), null))
      .catch((cause: unknown) => store(EMPTY_SCHEMA_MAP, { cause }));
    return () => {
      superseded = true;
    };
  }, [dataSourceType, paramsKey, discoverSchema]);

  const current = result && result.type === dataSourceType ? result : null;
  const error = current?.failure
    ? t("errors.loadFields", {
        detail: apiErrorMessage(current.failure.cause, t, "errors.loadDataSources"),
      })
    : null;

  return { schemaMap: current?.schemaMap ?? EMPTY_SCHEMA_MAP, error };
}
