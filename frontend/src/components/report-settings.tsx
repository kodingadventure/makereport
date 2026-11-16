import { Select, Stack, TextInput, Textarea } from "@mantine/core";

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
}: ReportSettingsProps) {
  return (
    <>
      <Stack gap="md">
        <TextInput
          label="Report Name"
          placeholder="e.g., Monthly Sales Report"
          value={name}
          onChange={(e) => onNameChange(e.currentTarget.value)}
        />

        <Textarea
          label="Description"
          placeholder="Describe what this report is for"
          value={description}
          onChange={(e) => onDescriptionChange(e.currentTarget.value)}
          minRows={2}
        />

        <TextInput
          label="Slug"
          description="Stable identifier a consumer app can hardcode to always resolve this template. Optional."
          placeholder="e.g., invoice-default"
          value={slug}
          onChange={(e) => onSlugChange(e.currentTarget.value)}
          error={slugError}
        />

        <Select
          label="Data Source"
          placeholder="Select a data source"
          data={sources}
          value={selectedDataSource}
          onChange={onDataSourceChange}
          clearable
        />
      </Stack>
    </>
  );
}
