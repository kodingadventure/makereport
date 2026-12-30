import { Select, Stack, Text, TextInput, Textarea } from "@mantine/core";
import type { SampleParamsDraft } from "../hooks/use-sample-params";
import { useLabels } from "../i18n/labels";
import SampleParamsInput from "./sample-params-input";

interface ReportSettingsProps {
  name: string;
  onNameChange: (_value: string) => void;
  description: string;
  onDescriptionChange: (_value: string) => void;
  slug: string;
  onSlugChange: (_value: string) => void;
  slugError?: string | null;
  selectedDataSource: string | null;
  onDataSourceChange: (_value: string | null) => void;
  sources: string[];
  dataSourceError?: string | null;
  sampleParams: SampleParamsDraft;
}

export default function ReportSettings({
  name,
  onNameChange,
  description,
  onDescriptionChange,
  slug,
  onSlugChange,
  slugError,
  selectedDataSource,
  onDataSourceChange,
  sources,
  dataSourceError,
  sampleParams,
}: ReportSettingsProps) {
  const { t } = useLabels();
  return (
    <>
      <Stack gap="md">
        <TextInput
          label={t("settings.reportName")}
          placeholder={t("settings.reportNamePlaceholder")}
          value={name}
          onChange={(e) => onNameChange(e.currentTarget.value)}
        />

        <Textarea
          label={t("settings.description")}
          placeholder={t("settings.descriptionPlaceholder")}
          value={description}
          onChange={(e) => onDescriptionChange(e.currentTarget.value)}
          minRows={2}
        />

        <TextInput
          label={t("settings.slug")}
          description={t("settings.slugDescription")}
          placeholder={t("settings.slugPlaceholder")}
          value={slug}
          onChange={(e) => onSlugChange(e.currentTarget.value)}
          error={slugError}
        />

        <Stack gap={4}>
          <Select
            label={t("settings.dataSource")}
            placeholder={t("settings.dataSourcePlaceholder")}
            data={sources}
            value={selectedDataSource}
            onChange={onDataSourceChange}
            error={dataSourceError}
            clearable
          />
          {dataSourceError && (
            <Text size="xs" c="dimmed">
              {t("settings.fieldsErrorHint")}
            </Text>
          )}
        </Stack>

        {selectedDataSource && <SampleParamsInput draft={sampleParams} />}
      </Stack>
    </>
  );
}
