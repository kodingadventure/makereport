import { Group, Select, Stack, TextInput } from "@mantine/core";
import { PageSettings as PageSettingsModel } from "../types";
import { useLabels } from "../i18n/labels";
import MarginInput from "./margin-input";

interface PageSettingsProps {
  page: PageSettingsModel;
  onChange: (_page: PageSettingsModel) => void;
}

const PAGE_SIZES = ["A3", "A4", "A5", "Letter", "Legal", "Custom"];

export default function PageSettings({ page, onChange }: PageSettingsProps) {
  const { t } = useLabels();
  const set = (patch: Partial<PageSettingsModel>) => onChange({ ...page, ...patch });

  return (
    <>
      <Stack gap="sm">
        <Select
          label={t("settings.pageSize")}
          data={PAGE_SIZES.map((size) =>
            size === "Custom" ? { value: size, label: t("settings.pageSizeCustom") } : size,
          )}
          value={page.size || "A4"}
          onChange={(v) => set({ size: v || "A4" })}
          allowDeselect={false}
        />

        {page.size === "Custom" && (
          <Group grow>
            <TextInput
              label={t("settings.width")}
              placeholder={t("settings.widthPlaceholder")}
              value={page.width || ""}
              onChange={(e) => set({ width: e.currentTarget.value })}
            />
            <TextInput
              label={t("settings.height")}
              placeholder={t("settings.heightPlaceholder")}
              value={page.height || ""}
              onChange={(e) => set({ height: e.currentTarget.value })}
            />
          </Group>
        )}

        <Select
          label={t("settings.orientation")}
          data={[
            { value: "portrait", label: t("settings.portrait") },
            { value: "landscape", label: t("settings.landscape") },
          ]}
          value={page.orientation || "portrait"}
          onChange={(v) => set({ orientation: v || "portrait" })}
          allowDeselect={false}
        />

        <MarginInput value={page.margin || ""} onChange={(margin) => set({ margin })} />
      </Stack>
    </>
  );
}
