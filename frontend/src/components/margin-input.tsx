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
import { IconLock, IconLockOpen } from "@tabler/icons-react";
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

const SIDES: { key: Side; label: string }[] = [
  { key: "top", label: "Top" },
  { key: "right", label: "Right" },
  { key: "bottom", label: "Bottom" },
  { key: "left", label: "Left" },
];

export default function MarginInput({ label = "Margin", value, onChange }: MarginInputProps) {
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
        {label}
      </Text>
      <SimpleGrid cols={2} spacing="xs">
        {SIDES.map(({ key, label: sideLabel }) => (
          <NumberInput
            key={key}
            label={sideLabel}
            size="xs"
            value={sides[key]}
            onChange={(v) => setSide(key, typeof v === "number" ? v : 0)}
          />
        ))}
      </SimpleGrid>
      <Group gap="xs" align="flex-end">
        <Select
          label="Unit"
          size="xs"
          data={MARGIN_UNITS}
          value={sides.unit}
          onChange={(v) => v && setUnit(v as MarginUnit)}
          style={{ flex: 1 }}
          allowDeselect={false}
        />
        <Tooltip label={locked ? "Unlock sides" : "Lock sides equal"}>
          <ActionIcon
            variant="light"
            size="lg"
            onClick={() => setLocked((l) => !l)}
            aria-label="Toggle uniform margin"
          >
            {locked ? <IconLock size={16} /> : <IconLockOpen size={16} />}
          </ActionIcon>
        </Tooltip>
      </Group>
    </Stack>
  );
}
