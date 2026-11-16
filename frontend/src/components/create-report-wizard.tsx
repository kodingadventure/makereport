import {
  Alert,
  Button,
  Card,
  Container,
  Group,
  Select,
  Stack,
  Text,
  TextInput,
  Textarea,
} from "@mantine/core";
import { IconAlertCircle, IconArrowLeft, IconArrowRight } from "@tabler/icons-react";
import { useEffect, useState } from "react";
import { useDataSources, useTemplates } from "../hooks/use-reports";
import { Field, Template, emptyConfig } from "../types";
import { slugConflictMessage } from "../utils/api-errors";
import { slugify } from "../utils/slug";
import FieldList from "./field-list";

interface CreateReportWizardProps {
  onBack: () => void;
  onCreated: (_template: Template) => void;
  onSaved?: (template: Template) => void;
}

function CreateReportForm({
  name,
  setName,
  description,
  setDescription,
  slug,
  onSlugChange,
  slugError,
  sources,
  selectedDataSource,
  setSelectedDataSource,
  fields,
  handleCreate,
  saving,
  error,
  setError,
  onBack,
}: {
  name: string;
  setName: (_v: string) => void;
  description: string;
  setDescription: (_v: string) => void;
  slug: string;
  onSlugChange: (_v: string) => void;
  slugError: string | null;
  sources: string[];
  selectedDataSource: string | null;
  setSelectedDataSource: (_v: string | null) => void;
  fields: Field[];
  handleCreate: () => Promise<void>;
  saving: boolean;
  error: string | null;
  setError: (_v: string | null) => void;
  onBack: () => void;
}) {
  return (
    <Stack gap="md">
      {error && (
        <Alert
          icon={<IconAlertCircle />}
          color="red"
          title="Error"
          withCloseButton
          onClose={() => setError(null)}
        >
          {error}
        </Alert>
      )}
      <Group justify="space-between">
        <Group>
          <Button variant="light" leftSection={<IconArrowLeft size={18} />} onClick={onBack}>
            Back
          </Button>
          <Text fw={700}>Create New Report</Text>
        </Group>
      </Group>
      <Container size="sm" my="xl" w="100%">
        <Card withBorder p="lg">
          <Stack gap="md">
            <Text fw={600} size="lg">
              Report Details
            </Text>
            <Text size="sm" c="dimmed">
              Design your report using a free-form Handlebars HTML template.
            </Text>
            <TextInput
              label="Report Name"
              placeholder="e.g., Monthly Sales Report"
              value={name}
              onChange={(e) => setName(e.currentTarget.value)}
              required
            />
            <Textarea
              label="Description"
              placeholder="Describe what this report is for"
              value={description}
              onChange={(e) => setDescription(e.currentTarget.value)}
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
              placeholder="Select a data source (optional)"
              data={sources}
              value={selectedDataSource}
              onChange={setSelectedDataSource}
              clearable
            />
            <FieldList fields={fields} />
            <Group justify="flex-end" mt="md">
              <Button
                rightSection={<IconArrowRight size={18} />}
                onClick={handleCreate}
                loading={saving}
                disabled={!name.trim()}
              >
                Create — Open Designer
              </Button>
            </Group>
          </Stack>
        </Card>
      </Container>
    </Stack>
  );
}

const NO_FIELDS: Field[] = [];

export default function CreateReportWizard({
  onBack,
  onCreated,
  onSaved,
}: CreateReportWizardProps) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  // The slug follows the name until the user edits the slug field directly;
  // the first manual edit stops further auto-derivation.
  const [slugOverride, setSlugOverride] = useState<string | null>(null);
  const slug = slugOverride ?? slugify(name);
  const [slugError, setSlugError] = useState<string | null>(null);
  const [selectedDataSource, setSelectedDataSource] = useState<string | null>(null);
  const [discoveredFields, setFields] = useState<Field[]>(NO_FIELDS);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const { sources, listDataSources, discoverFields } = useDataSources();
  const { createTemplate } = useTemplates();

  const fields = selectedDataSource ? discoveredFields : NO_FIELDS;

  const handleSlugChange = (value: string) => {
    setSlugOverride(value);
  };

  useEffect(() => {
    listDataSources().catch(() => {});
  }, [listDataSources]);
  useEffect(() => {
    if (!selectedDataSource) return;
    discoverFields(selectedDataSource)
      .then(setFields)
      .catch(() => {});
  }, [selectedDataSource, discoverFields]);

  const handleCreate = async () => {
    if (!name.trim()) {
      setError("Report name is required");
      return;
    }
    try {
      setSaving(true);
      setError(null);
      setSlugError(null);
      const template = await createTemplate({
        name,
        description,
        slug,
        dataSource: { type: selectedDataSource || "", staticParams: {} },
        config: emptyConfig(),
      });
      onSaved?.(template);
      onCreated(template);
    } catch (err) {
      const conflict = slugConflictMessage(err);
      if (conflict) {
        setSlugError(conflict);
      } else {
        setError(err instanceof Error ? err.message : "Failed to create report");
      }
    } finally {
      setSaving(false);
    }
  };

  return (
    <CreateReportForm
      name={name}
      setName={setName}
      description={description}
      setDescription={setDescription}
      slug={slug}
      onSlugChange={handleSlugChange}
      slugError={slugError}
      sources={sources}
      selectedDataSource={selectedDataSource}
      setSelectedDataSource={setSelectedDataSource}
      fields={fields}
      handleCreate={handleCreate}
      saving={saving}
      error={error}
      setError={setError}
      onBack={onBack}
    />
  );
}
