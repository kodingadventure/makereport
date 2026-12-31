import { Select, Stack, Text } from "@mantine/core";
import type { SampleParamsDraft } from "../hooks/use-sample-params";
import { useLabels } from "../i18n/labels";
import SampleParamsInput from "./sample-params-input";

interface DataSettingsProps {
  selectedDataSource: string | null;
  onDataSourceChange: (_value: string | null) => void;
  sources: string[];
  // Why the fields of the data source cannot be read, in full and as the bare
  // detail.
  error?: string | null;
  errorDetail?: string | null;
  // True when the fields were read with sample parameters: those are then the
  // first thing to check, rather than the data source.
  hasSampleParams?: boolean;
  sampleParams: SampleParamsDraft;
}

export default function DataSettings({
  selectedDataSource,
  onDataSourceChange,
  sources,
  error,
  errorDetail,
  hasSampleParams,
  sampleParams,
}: DataSettingsProps) {
  const { t } = useLabels();
  const sourceError = hasSampleParams ? null : error;
  const paramsError =
    hasSampleParams && error
      ? t("settings.sampleParamsFetchError", { detail: errorDetail ?? "" })
      : null;
  return (
    <Stack gap="md">
      <Stack gap={4}>
        <Select
          label={t("settings.dataSource")}
          placeholder={t("settings.dataSourcePlaceholder")}
          data={sources}
          value={selectedDataSource}
          onChange={onDataSourceChange}
          error={sourceError}
          clearable
        />
        {sourceError && (
          <Text size="xs" c="dimmed">
            {t("settings.fieldsErrorHint")}
          </Text>
        )}
      </Stack>

      {selectedDataSource && <SampleParamsInput draft={sampleParams} fetchError={paramsError} />}
    </Stack>
  );
}
