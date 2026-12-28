import { useEffect, useRef, useState } from "react";
import { ActionIcon, Group, Select, SimpleGrid, Stack, Text, Tooltip } from "@mantine/core";
import type { MakeReportLabelKey } from "../../embed/makereport-designer-labels";
import { IconLock, IconLockOpen } from "@tabler/icons-react";
import { useLabels } from "../i18n/labels";
import {
  MARGIN_UNITS,
  MarginSides,
  MarginUnit,
  convertMarginShorthand,
  convertMarginUnit,
  isUniform,
  parseMarginShorthand,
  serializeMargin,
} from "./margin-utils";
import UnitNumberInput from "./unit-number-input";

interface MarginInputProps {
  label?: string;
  value: string;
  onChange: (_value: string) => void;
  // Off when the unit is picked outside, as in Page Settings.
  withUnit?: boolean;
}

type Side = Exclude<keyof MarginSides, "unit">;

const SIDES: { key: Side; label: MakeReportLabelKey }[] = [
  { key: "top", label: "settings.marginTop" },
  { key: "right", label: "settings.marginRight" },
  { key: "bottom", label: "settings.marginBottom" },
  { key: "left", label: "settings.marginLeft" },
];

// True when `next` is `previous` in another unit, rather than another margin.
function isUnitSwitch(previous: string, next: string): boolean {
  const { unit } = parseMarginShorthand(next);
  if (unit === parseMarginShorthand(previous).unit) return false;
  return next === convertMarginShorthand(previous, unit);
}

function useMarginSides(value: string, onChange: (_value: string) => void) {
  const seen = useRef(value);
  const [sides, setSides] = useState<MarginSides>(() => parseMarginShorthand(value));
  const [locked, setLocked] = useState(() => isUniform(parseMarginShorthand(value)));

  useEffect(() => {
    if (value === seen.current) return;
    const previous = seen.current;
    seen.current = value;
    const next = parseMarginShorthand(value);
    setSides(next);
    if (!isUnitSwitch(previous, value)) setLocked(isUniform(next));
  }, [value]);

  const emit = (next: MarginSides) => {
    setSides(next);
    const str = serializeMargin(next);
    seen.current = str;
    onChange(str);
  };

  return { sides, locked, emit, toggleLock: () => setLocked((l) => !l) };
}

function LockButton({ locked, onClick }: { locked: boolean; onClick: () => void }) {
  const { t } = useLabels();
  return (
    <Tooltip label={locked ? t("settings.unlockSides") : t("settings.lockSides")}>
      <ActionIcon
        variant="light"
        size="lg"
        onClick={onClick}
        aria-label={t("settings.toggleUniformMargin")}
      >
        {locked ? <IconLock size={16} /> : <IconLockOpen size={16} />}
      </ActionIcon>
    </Tooltip>
  );
}

export default function MarginInput({ label, value, onChange, withUnit = true }: MarginInputProps) {
  const { t } = useLabels();
  const { sides, locked, emit, toggleLock } = useMarginSides(value, onChange);
  const lockButton = <LockButton locked={locked} onClick={toggleLock} />;

  const setSide = (side: Side, num: number) => {
    if (locked) {
      emit({ ...sides, top: num, right: num, bottom: num, left: num });
    } else {
      emit({ ...sides, [side]: num });
    }
  };

  return (
    <Stack gap={4}>
      <Group justify="space-between">
        <Text size="sm" fw={500}>
          {label ?? t("settings.margin")}
        </Text>
        {!withUnit && lockButton}
      </Group>
      <SimpleGrid cols={2} spacing="xs">
        {SIDES.map(({ key, label: sideLabel }) => (
          <UnitNumberInput
            key={key}
            label={t(sideLabel)}
            size="xs"
            unit={sides.unit}
            value={sides[key]}
            onChange={(v) => setSide(key, v === "" ? 0 : v)}
          />
        ))}
      </SimpleGrid>
      {withUnit && (
        <Group gap="xs" align="flex-end">
          <Select
            label={t("settings.unit")}
            size="xs"
            data={MARGIN_UNITS}
            value={sides.unit}
            onChange={(v) => v && emit(convertMarginUnit(sides, v as MarginUnit))}
            style={{ flex: 1 }}
            allowDeselect={false}
          />
          {lockButton}
        </Group>
      )}
    </Stack>
  );
}
