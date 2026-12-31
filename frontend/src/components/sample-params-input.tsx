import {
  ActionIcon,
  Button,
  Group,
  Paper,
  SegmentedControl,
  Select,
  Stack,
  Text,
  TextInput,
  Textarea,
} from "@mantine/core";
import { IconPlus, IconX } from "@tabler/icons-react";
import type { SampleParamsDraft, SampleParamsView } from "../hooks/use-sample-params";
import { useLabels } from "../i18n/labels";
import type { ParamRow, ParamType, RowError } from "./sample-params";

const JSON_EXAMPLE = '{"id": 7}';

const TYPE_LABELS = {
  text: "settings.sampleParamsText",
  number: "settings.sampleParamsNumber",
  boolean: "settings.sampleParamsBoolean",
} as const;

interface RowProps {
  row: ParamRow;
  error: RowError | undefined;
  draft: SampleParamsDraft;
}

function ValueInput({ row, error, draft }: RowProps) {
  const { t } = useLabels();
  // A fixed row's value is named after its parameter, to tell the rows apart.
  const label = row.fixed ? row.name : t("settings.sampleParamsValue");
  if (row.type === "boolean") {
    return (
      <Select
        aria-label={label}
        placeholder={t("settings.sampleParamsValue")}
        data={[
          { value: "true", label: t("settings.sampleParamsYes") },
          { value: "false", label: t("settings.sampleParamsNo") },
        ]}
        value={row.value || null}
        onChange={(value) => draft.chooseValue(row.id, value ?? "")}
        // Only a declared parameter can be left without a value.
        clearable={row.fixed}
        allowDeselect={false}
        size="xs"
        flex={1}
        miw={0}
      />
    );
  }
  return (
    <TextInput
      aria-label={label}
      placeholder={t("settings.sampleParamsValue")}
      value={row.value}
      onChange={(e) => draft.setValue(row.id, e.currentTarget.value)}
      onBlur={draft.commit}
      error={error?.value && t("settings.sampleParamsNumberInvalid")}
      size="xs"
      flex={1}
      miw={0}
    />
  );
}

// A parameter the data source declares: only its value can be changed.
function FixedRow({ row, error, draft }: RowProps) {
  const { t } = useLabels();
  return (
    <Stack gap={4}>
      <Group gap={4} wrap="nowrap" justify="space-between" align="flex-start">
        <Text size="xs" fw={500} miw={0} style={{ overflowWrap: "anywhere" }}>
          {row.name}
        </Text>
        <Text size="xs" c="dimmed" style={{ flexShrink: 0 }}>
          {t(TYPE_LABELS[row.type])}
        </Text>
      </Group>
      <Group gap={4} wrap="nowrap" align="flex-start">
        <ValueInput row={row} error={error} draft={draft} />
      </Group>
    </Stack>
  );
}

// One parameter on two lines, to fit the narrow side panel.
function ParameterRow({ row, error, draft }: RowProps) {
  const { t } = useLabels();
  const nameErrors = {
    required: "settings.sampleParamsNameRequired",
    duplicate: "settings.sampleParamsNameDuplicate",
  } as const;
  return (
    <Stack gap={4}>
      <Group gap={4} wrap="nowrap" align="flex-start">
        <TextInput
          aria-label={t("settings.sampleParamsName")}
          placeholder={t("settings.sampleParamsName")}
          value={row.name}
          onChange={(e) => draft.setName(row.id, e.currentTarget.value)}
          onBlur={draft.commit}
          error={error?.name && t(nameErrors[error.name])}
          size="xs"
          flex={1}
        />
        <ActionIcon
          variant="subtle"
          color="gray"
          aria-label={t("settings.sampleParamsRemove", { name: row.name })}
          onClick={() => draft.removeRow(row.id)}
        >
          <IconX size={14} />
        </ActionIcon>
      </Group>
      <Group gap={4} wrap="nowrap" align="flex-start">
        <Select
          aria-label={t("settings.sampleParamsType")}
          data={Object.entries(TYPE_LABELS).map(([value, key]) => ({ value, label: t(key) }))}
          value={row.type}
          onChange={(type) => type && draft.setType(row.id, type as ParamType)}
          allowDeselect={false}
          size="xs"
          w={100}
        />
        <ValueInput row={row} error={error} draft={draft} />
      </Group>
    </Stack>
  );
}

// Why the data could not be read with these values.
function FetchError({ message }: { message: string | null | undefined }) {
  if (!message) return null;
  return (
    <Text size="xs" c="var(--mantine-color-error)" style={{ overflowWrap: "anywhere" }}>
      {message}
    </Text>
  );
}

interface InputProps {
  draft: SampleParamsDraft;
  fetchError?: string | null;
}

function RowList({ rows, draft }: { rows: ParamRow[]; draft: SampleParamsDraft }) {
  return rows.map((row) => {
    const Row = row.fixed ? FixedRow : ParameterRow;
    return (
      <Paper key={row.id} withBorder p="xs">
        <Row row={row} error={draft.errors[row.id]} draft={draft} />
      </Paper>
    );
  });
}

// The declared parameters first, apart from the ones added by hand.
function ParameterRows({ draft, fetchError }: InputProps) {
  const { t } = useLabels();
  const known = draft.rows.filter((row) => row.fixed);
  const added = draft.rows.filter((row) => !row.fixed);
  return (
    <Stack gap="xs" align="stretch">
      {known.length > 0 && (
        <>
          <Text size="xs" fw={500}>
            {t("settings.sampleParamsKnown")}
          </Text>
          <RowList rows={known} draft={draft} />
          <FetchError message={fetchError} />
        </>
      )}
      <Text size="xs" c="dimmed">
        {t(
          draft.hasDeclared
            ? "settings.sampleParamsOthersHint"
            : "settings.sampleParamsUndeclaredHint",
        )}
      </Text>
      <RowList rows={added} draft={draft} />
      {known.length === 0 && <FetchError message={fetchError} />}
      <Button
        variant="subtle"
        size="xs"
        leftSection={<IconPlus size={14} />}
        onClick={draft.addRow}
        style={{ alignSelf: "flex-start" }}
      >
        {t("settings.sampleParamsAdd")}
      </Button>
    </Stack>
  );
}

export default function SampleParamsInput({ draft, fetchError }: InputProps) {
  const { t, locale } = useLabels();
  // Handlebars, so not a label of its own: only the word inside is translated.
  const example = locale.split("-")[0] === "id" ? "{{nama}}" : "{{name}}";
  return (
    <Stack gap="xs">
      <div>
        <Text size="sm" fw={500}>
          {t("settings.sampleParams")}
        </Text>
        <Text size="xs" c="dimmed">
          {t("settings.sampleParamsDescription", { example })}
        </Text>
      </div>
      <SegmentedControl
        aria-label={t("settings.sampleParams")}
        size="xs"
        fullWidth
        data={[
          {
            value: "rows",
            label: t("settings.sampleParamsRows"),
            disabled: !draft.rowsAvailable,
          },
          { value: "json", label: t("settings.sampleParamsJson") },
        ]}
        value={draft.view}
        onChange={(view) => draft.setView(view as SampleParamsView)}
      />
      {!draft.rowsAvailable && (
        <Text size="xs" c="dimmed">
          {t("settings.sampleParamsRowsUnavailable")}
        </Text>
      )}
      {draft.view === "rows" ? (
        <ParameterRows draft={draft} fetchError={fetchError} />
      ) : (
        <Textarea
          aria-label={t("settings.sampleParamsJson")}
          placeholder={JSON_EXAMPLE}
          value={draft.json}
          onChange={(e) => draft.setJson(e.currentTarget.value)}
          onBlur={draft.commit}
          error={
            draft.jsonInvalid && t("settings.sampleParamsJsonInvalid", { example: JSON_EXAMPLE })
          }
          autosize
          minRows={3}
          maxRows={12}
          spellCheck={false}
          styles={{ input: { fontFamily: "var(--mantine-font-family-monospace)" } }}
        />
      )}
      {draft.view === "json" && <FetchError message={fetchError} />}
    </Stack>
  );
}
