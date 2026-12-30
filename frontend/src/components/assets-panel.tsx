import {
  ActionIcon,
  Alert,
  Button,
  Card,
  FileButton,
  Group,
  Image,
  Loader,
  SimpleGrid,
  Stack,
  Text,
  TextInput,
} from "@mantine/core";
import { IconInfoCircle, IconPhoto, IconTrash, IconUpload, IconX } from "@tabler/icons-react";
import { useState } from "react";
import { useApi } from "../api/api-context";
import ConfirmDialog from "./confirm-dialog";
import type { AssetLibrary } from "../hooks/use-assets";
import { useLabels } from "../i18n/labels";
import type { Asset } from "../types";

interface AssetsPanelProps {
  library: AssetLibrary;
  onInsert: (_snippet: string) => void;
}

// Matches the server-side pattern (assets.go assetIDPattern):
// lowercase alphanumeric segments separated by single hyphens.
const ASSET_ID_PATTERN = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

// The image types the upload accepts. Not "image/*": the server refuses SVG,
// because its content sniffing never reports image/svg+xml.
const UPLOAD_IMAGE_TYPES = "image/png,image/jpeg,image/gif,image/webp";

// filenameToKebabCase turns an uploaded filename into a suggested asset ID,
// e.g. "Company Logo.png" -> "company-logo". The user can edit it before
// upload; the extension is dropped since it carries no identifying meaning.
function filenameToKebabCase(filename: string): string {
  const base = filename.replace(/\.[^./]+$/, "");
  return base
    .toLowerCase()
    .replace(/[\s_]+/g, "-")
    .replace(/[^a-z0-9-]/g, "")
    .replace(/-+/g, "-")
    .replace(/^-+|-+$/g, "");
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  return `${(bytes / 1024).toFixed(0)} KB`;
}

interface PendingUploadFormProps {
  file: File;
  assetId: string;
  onAssetIdChange: (_value: string) => void;
  idError: string | null;
  loading: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

function PendingUploadForm({
  file,
  assetId,
  onAssetIdChange,
  idError,
  loading,
  onConfirm,
  onCancel,
}: PendingUploadFormProps) {
  const { t } = useLabels();
  return (
    <Card withBorder p="xs">
      <Stack gap="xs">
        <Text size="xs" c="dimmed">
          {file.name} ({formatSize(file.size)})
        </Text>
        <TextInput
          label={t("assets.idLabel")}
          description={t("assets.idDescription")}
          placeholder={t("assets.idPlaceholder")}
          value={assetId}
          onChange={(e) => onAssetIdChange(e.currentTarget.value)}
          error={idError}
          size="xs"
        />
        <Group gap="xs">
          <Button size="compact-xs" loading={loading} onClick={onConfirm}>
            {t("assets.upload")}
          </Button>
          <Button
            size="compact-xs"
            variant="subtle"
            color="gray"
            leftSection={<IconX size={14} />}
            onClick={onCancel}
          >
            {t("assets.cancel")}
          </Button>
        </Group>
      </Stack>
    </Card>
  );
}

interface AssetCardProps {
  asset: Asset;
  onInsert: (_snippet: string) => void;
  onDelete: (_asset: Asset) => void;
}

function AssetCard({ asset, onInsert, onDelete }: AssetCardProps) {
  const api = useApi();
  const { t } = useLabels();
  return (
    <Card withBorder padding="sm">
      <Image
        src={api.assetContentUrl(asset.id)}
        alt={asset.name}
        h={100}
        fit="contain"
        fallbackSrc="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg'%3E%3C/svg%3E"
      />
      <Stack gap={2} mt="sm">
        <Text size="xs" fw={500} truncate>
          {asset.name}
        </Text>
        <Text size="xs" c="dimmed" ff="monospace" truncate>
          {asset.id}
        </Text>
        <Text size="xs" c="dimmed">
          {formatSize(asset.size)}
        </Text>
      </Stack>
      <Group gap="xs" mt="xs" justify="space-between" wrap="nowrap">
        <Button
          size="compact-xs"
          variant="filled"
          leftSection={<IconPhoto size={14} />}
          onClick={() => onInsert(`<img src="{{asset "${asset.id}"}}">`)}
        >
          {t("assets.insert")}
        </Button>
        <ActionIcon
          size="sm"
          variant="subtle"
          color="red"
          aria-label={t("assets.delete", { name: asset.name })}
          onClick={() => onDelete(asset)}
        >
          <IconTrash size={14} />
        </ActionIcon>
      </Group>
    </Card>
  );
}

export default function AssetsPanel({ library, onInsert }: AssetsPanelProps) {
  const { t } = useLabels();
  const { assets, loading, error, uploadAsset, deleteAsset } = library;
  const [pendingFile, setPendingFile] = useState<File | null>(null);
  const [assetId, setAssetId] = useState("");
  const [idError, setIdError] = useState<string | null>(null);
  const [pendingDelete, setPendingDelete] = useState<Asset | null>(null);

  const handleFileSelect = (file: File | null) => {
    if (!file) return;
    setPendingFile(file);
    setAssetId(filenameToKebabCase(file.name));
    setIdError(null);
  };

  const handleCancelUpload = () => {
    setPendingFile(null);
    setAssetId("");
    setIdError(null);
  };

  const handleConfirmUpload = async () => {
    if (!pendingFile) return;
    if (!ASSET_ID_PATTERN.test(assetId)) {
      setIdError(t("assets.idInvalid"));
      return;
    }
    try {
      await uploadAsset(assetId, pendingFile);
      setPendingFile(null);
      setAssetId("");
      setIdError(null);
    } catch {
      // Shown through `error`
    }
  };

  const handleConfirmDelete = async () => {
    const target = pendingDelete;
    if (!target) return;
    setPendingDelete(null);
    try {
      await deleteAsset(target.id);
    } catch {
      // Shown through `error`
    }
  };

  return (
    <Card withBorder p="md">
      <Stack gap="md">
        <Group justify="space-between">
          <Text fw={600} size="sm">
            {t("assets.title")}
          </Text>
          {!pendingFile && (
            <FileButton onChange={handleFileSelect} accept={UPLOAD_IMAGE_TYPES}>
              {(props) => (
                <Button {...props} size="compact-sm" leftSection={<IconUpload size={14} />}>
                  {t("assets.uploadImage")}
                </Button>
              )}
            </FileButton>
          )}
        </Group>

        <Text size="xs" c="dimmed">
          {t("assets.uploadTypes")}
        </Text>

        {pendingFile && (
          <PendingUploadForm
            file={pendingFile}
            assetId={assetId}
            onAssetIdChange={(value) => {
              setAssetId(value);
              setIdError(null);
            }}
            idError={idError}
            loading={loading}
            onConfirm={handleConfirmUpload}
            onCancel={handleCancelUpload}
          />
        )}

        {error && (
          <Text size="sm" c="red">
            {error}
          </Text>
        )}

        {assets.length > 0 && (
          <Alert variant="light" icon={<IconInfoCircle />}>
            {t("assets.usageHint")}
          </Alert>
        )}

        {loading && assets.length === 0 ? (
          <Group justify="center">
            <Loader size="sm" />
          </Group>
        ) : assets.length === 0 ? (
          <Text size="sm" c="dimmed">
            {t("assets.empty")}
          </Text>
        ) : (
          <SimpleGrid minColWidth="160px">
            {assets.map((asset) => (
              <AssetCard
                key={asset.id}
                asset={asset}
                onInsert={onInsert}
                onDelete={setPendingDelete}
              />
            ))}
          </SimpleGrid>
        )}
      </Stack>
      <ConfirmDialog
        opened={pendingDelete !== null}
        title={t("assets.deleteTitle", { name: pendingDelete?.name ?? "" })}
        message={t("assets.confirmDelete")}
        confirmLabel={t("assets.deleteConfirm")}
        cancelLabel={t("assets.cancel")}
        onConfirm={handleConfirmDelete}
        onCancel={() => setPendingDelete(null)}
      />
    </Card>
  );
}
