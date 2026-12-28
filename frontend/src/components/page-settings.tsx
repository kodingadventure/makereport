import { Group, Select, Stack } from "@mantine/core";
import { PageSettings as PageSettingsModel } from "../types";
import { useLabels } from "../i18n/labels";
import MarginInput from "./margin-input";
import { MARGIN_UNITS, MarginUnit } from "./margin-utils";
import {
  changePageSize,
  changePageUnit,
  dimensionIn,
  formatDimension,
  pageUnit,
} from "./page-size-utils";
import UnitNumberInput from "./unit-number-input";

interface PageSettingsProps {
  page: PageSettingsModel;
  onChange: (_page: PageSettingsModel) => void;
}

const PAGE_SIZES = ["A3", "A4", "A5", "Letter", "Legal", "Custom"];

function CustomSize({ page, onChange }: PageSettingsProps) {
  const { t } = useLabels();
  const unit = pageUnit(page);

  return (
    <Group grow align="flex-start">
      {(["width", "height"] as const).map((key) => {
        const value = dimensionIn(page[key], unit);
        return (
          <UnitNumberInput
            key={key}
            label={t(`settings.${key}`)}
            unit={unit}
            value={value}
            allowNegative={false}
            error={value === "" && t("settings.dimensionInvalid")}
            onChange={(v) => onChange({ ...page, [key]: formatDimension(v, unit) })}
          />
        );
      })}
    </Group>
  );
}

export default function PageSettings({ page, onChange }: PageSettingsProps) {
  const { t } = useLabels();
  const set = (patch: Partial<PageSettingsModel>) => onChange({ ...page, ...patch });
  const size = page.size || "A4";
  const unit = pageUnit(page);

  return (
    <>
      <Stack gap="sm">
        <Select
          label={t("settings.pageSize")}
          data={PAGE_SIZES.map((s) =>
            s === "Custom" ? { value: s, label: t("settings.pageSizeCustom") } : s,
          )}
          value={size}
          onChange={(v) => v && v !== size && onChange(changePageSize(page, v))}
          allowDeselect={false}
        />

        <Select
          label={t("settings.unit")}
          data={MARGIN_UNITS}
          value={unit}
          onChange={(v) => v && v !== unit && onChange(changePageUnit(page, v as MarginUnit))}
          allowDeselect={false}
        />

        {size === "Custom" ? (
          <CustomSize page={page} onChange={onChange} />
        ) : (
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
        )}

        <MarginInput
          value={page.margin || ""}
          onChange={(margin) => set({ margin })}
          withUnit={false}
        />
      </Stack>
    </>
  );
}
