import { useState } from "react";
import { NumberInput, type NumberInputProps } from "@mantine/core";
import type { MarginUnit } from "./margin-utils";

interface UnitNumberInputProps extends Omit<NumberInputProps, "value" | "onChange" | "suffix"> {
  value: number | "";
  unit: MarginUnit;
  onChange: (_value: number | "") => void;
}

// A number field with its unit as a suffix. While it is being edited it keeps
// the typed text, so "29." or "0." is not rewritten from the stored value.
export default function UnitNumberInput({
  value,
  unit,
  onChange,
  onBlur,
  ...props
}: UnitNumberInputProps) {
  const [draft, setDraft] = useState<number | string | null>(null);

  return (
    <NumberInput
      {...props}
      suffix={` ${unit}`}
      value={draft ?? value}
      onChange={(next) => {
        setDraft(next);
        const num = typeof next === "number" ? next : parseFloat(String(next));
        onChange(Number.isNaN(num) ? "" : num);
      }}
      onBlur={(event) => {
        setDraft(null);
        onBlur?.(event);
      }}
    />
  );
}
