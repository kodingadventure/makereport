import { Switch } from "@mantine/core";
import { useLabels } from "../i18n/labels";

interface BuiltInStylesSwitchProps {
  // True when the template has turned the built-in CSS off.
  disabled: boolean | undefined;
  // Receives true when turned off and undefined when turned on, so the saved
  // JSON stays clean.
  onChange: (_disabled: true | undefined) => void;
}

export default function BuiltInStylesSwitch({ disabled, onChange }: BuiltInStylesSwitchProps) {
  const { t } = useLabels();
  return (
    <Switch
      label={t("settings.builtInStyles")}
      description={t("settings.builtInStylesHint")}
      checked={!disabled}
      onChange={(e) => onChange(e.currentTarget.checked ? undefined : true)}
    />
  );
}
