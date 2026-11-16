import { Group, Select, Stack, TextInput } from "@mantine/core";
import { PageSettings as PageSettingsModel } from "../types";
import MarginInput from "./margin-input";

interface PageSettingsProps {
  page: PageSettingsModel;
  onChange: (_page: PageSettingsModel) => void;
}

const PAGE_SIZES = ["A3", "A4", "A5", "Letter", "Legal", "Custom"];

export default function PageSettings({ page, onChange }: PageSettingsProps) {
  const set = (patch: Partial<PageSettingsModel>) => onChange({ ...page, ...patch });

  return (
    <>
      <Stack gap="sm">
        <Select
          label="Page Size"
          data={PAGE_SIZES}
          value={page.size || "A4"}
          onChange={(v) => set({ size: v || "A4" })}
        />

        {page.size === "Custom" && (
          <Group grow>
            <TextInput
              label="Width"
              placeholder="e.g., 100mm"
              value={page.width || ""}
              onChange={(e) => set({ width: e.currentTarget.value })}
            />
            <TextInput
              label="Height"
              placeholder="e.g., 150mm"
              value={page.height || ""}
              onChange={(e) => set({ height: e.currentTarget.value })}
            />
          </Group>
        )}

        <Select
          label="Orientation"
          data={[
            { value: "portrait", label: "Portrait" },
            { value: "landscape", label: "Landscape" },
          ]}
          value={page.orientation || "portrait"}
          onChange={(v) => set({ orientation: v || "portrait" })}
        />

        <MarginInput value={page.margin || ""} onChange={(margin) => set({ margin })} />
      </Stack>
    </>
  );
}
