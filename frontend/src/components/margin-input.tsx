import { useEffect, useRef, useState } from "react";
import {
  ActionIcon,
  Group,
  NumberInput,
  Select,
  SimpleGrid,
  Stack,
  Text,
  Tooltip,
} from "@mantine/core";
import type { MakeReportLabelKey } from "../../embed/makereport-designer-labels";
import { IconLock, IconLockOpen } from "@tabler/icons-react";
import { useLabels } from "../i18n/labels";
import {
  MARGIN_UNITS,
  MarginSides,
  MarginUnit,
  convertMarginUnit,
  isUniform,
  parseMarginShorthand,
  serializeMargin,
} from "./margin-utils";

interface MarginInputProps {
  label?: string;
  value: string;
  onChange: (_value: string) => void;
}

type Side = Exclude<keyof MarginSides, "unit">;

const SIDES: { key: Side; label: MakeReportLabelKey }[] = [
  { key: "top", label: "settings.marginTop" },
  { key: "right", label: "settings.marginRight" },
  { key: "bottom", label: "settings.marginBottom" },
  { key: "left", label: "settings.marginLeft" },
];

export default function MarginInput({ label, value, onChange }: MarginInputProps) {
  const { t } = useLabels();
  const lastEmitted = useRef(value);
  const [sides, setSides] = useState<MarginSides>(() => parseMarginShorthand(value));
  const [locked, setLocked] = useState(() => isUniform(parseMarginShorthand(value)));

  useEffect(() => {
    if (value === lastEmitted.current) return;
    const next = parseMarginShorthand(value);
    setSides(next);
    setLocked(isUniform(next));
  }, [value]);

  const emit = (next: MarginSides) => {
    setSides(next);
    const str = serializeMargin(next);
    lastEmitted.current = str;
    onChange(str);
  };

  const setSide = (side: Side, num: number) => {
    if (locked) {
      emit({ ...sides, top: num, right: num, bottom: num, left: num });
    } else {
      emit({ ...sides, [side]: num });
    }
  };

  const setUnit = (unit: MarginUnit) => {
    emit(convertMarginUnit(sides, unit));
  };

  return (
    <Stack gap={4}>
      <Text size="sm" fw={500}>
        {label ?? t("settings.margin")}
      </Text>
      <SimpleGrid cols={2} spacing="xs">
        {SIDES.map(({ key, label: sideLabel }) => (
          <NumberInput
            key={key}
            label={t(sideLabel)}
            size="xs"
            value={sides[key]}
            onChange={(v) => setSide(key, typeof v === "number" ? v : 0)}
          />
        ))}
      </SimpleGrid>
      <Group gap="xs" align="flex-end">
        <Select
          label={t("settings.unit")}
          size="xs"
          data={MARGIN_UNITS}
          value={sides.unit}
          onChange={(v) => v && setUnit(v as MarginUnit)}
          style={{ flex: 1 }}
          allowDeselect={false}
        />
        <Tooltip label={locked ? t("settings.unlockSides") : t("settings.lockSides")}>
          <ActionIcon
            variant="light"
            size="lg"
            onClick={() => setLocked((l) => !l)}
            aria-label={t("settings.toggleUniformMargin")}
          >
            {locked ? <IconLock size={16} /> : <IconLockOpen size={16} />}
          </ActionIcon>
        </Tooltip>
      </Group>
    </Stack>
  );
}
