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
import { useSchemaMap } from "../hooks/use-schema-map";
import { useLabels } from "../i18n/labels";
import { SchemaNode, Template, emptyConfig } from "../types";
import { apiErrorMessage, slugConflictMessage } from "../utils/api-errors";
import { slugify } from "../utils/slug";
import SchemaFieldList from "./schema-field-list";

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
  schemaMap,
  schemaError,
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
  schemaMap: Record<string, SchemaNode>;
  schemaError: string | null;
  handleCreate: () => Promise<void>;
  saving: boolean;
  error: string | null;
  setError: (_v: string | null) => void;
  onBack: () => void;
}) {
  const { t } = useLabels();
  return (
    <Stack gap="md">
      {error && (
        <Alert
          icon={<IconAlertCircle />}
          color="red"
          title={t("wizard.error")}
          withCloseButton
          onClose={() => setError(null)}
        >
          {error}
        </Alert>
      )}
      <Group justify="space-between">
        <Group>
          <Button variant="light" leftSection={<IconArrowLeft size={18} />} onClick={onBack}>
            {t("wizard.back")}
          </Button>
          <Text fw={700}>{t("wizard.title")}</Text>
        </Group>
      </Group>
      <Container size="sm" my="xl" w="100%">
        <Card withBorder p="lg">
          <Stack gap="md">
            <Text fw={600} size="lg">
              {t("wizard.detailsTitle")}
            </Text>
            <Text size="sm" c="dimmed">
              {t("wizard.intro")}
            </Text>
            <TextInput
              label={t("wizard.nameLabel")}
              placeholder={t("wizard.namePlaceholder")}
              value={name}
              onChange={(e) => setName(e.currentTarget.value)}
              required
            />
            <Textarea
              label={t("wizard.descriptionLabel")}
              placeholder={t("wizard.descriptionPlaceholder")}
              value={description}
              onChange={(e) => setDescription(e.currentTarget.value)}
              minRows={2}
            />
            <TextInput
              label={t("wizard.slugLabel")}
              description={t("wizard.slugDescription")}
              placeholder={t("wizard.slugPlaceholder")}
              value={slug}
              onChange={(e) => onSlugChange(e.currentTarget.value)}
              error={slugError}
            />
            <Stack gap={4}>
              <Select
                label={t("wizard.dataSourceLabel")}
                placeholder={t("wizard.dataSourcePlaceholder")}
                data={sources}
                value={selectedDataSource}
                onChange={setSelectedDataSource}
                error={schemaError}
                clearable
              />
              {schemaError && (
                <Text size="xs" c="dimmed">
                  {t("wizard.fieldsErrorHint")}
                </Text>
              )}
            </Stack>
            {Object.keys(schemaMap).length > 0 && (
              <Stack gap="xs">
                <Text fw={600} size="sm">
                  {t("settings.availableFields")}
                </Text>
                <SchemaFieldList schemaMap={schemaMap} />
              </Stack>
            )}
            <Group justify="flex-end" mt="md">
              <Button
                rightSection={<IconArrowRight size={18} />}
                onClick={handleCreate}
                loading={saving}
                disabled={!name.trim()}
              >
                {t("wizard.submit")}
              </Button>
            </Group>
          </Stack>
        </Card>
      </Container>
    </Stack>
  );
}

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
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const { sources, listDataSources, discoverSchema } = useDataSources();
  const { createTemplate } = useTemplates();
  const { t } = useLabels();

  const { schemaMap, error: schemaError } = useSchemaMap(selectedDataSource, {}, discoverSchema);

  const handleSlugChange = (value: string) => {
    setSlugOverride(value);
  };

  useEffect(() => {
    listDataSources().catch(() => {});
  }, [listDataSources]);

  const handleCreate = async () => {
    if (!name.trim()) {
      setError(t("wizard.nameRequired"));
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
      const conflict = slugConflictMessage(err, t);
      if (conflict) {
        setSlugError(conflict);
      } else {
        setError(apiErrorMessage(err, t, "wizard.createFailed"));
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
      schemaMap={schemaMap}
      schemaError={schemaError}
      handleCreate={handleCreate}
      saving={saving}
      error={error}
      setError={setError}
      onBack={onBack}
    />
  );
}
