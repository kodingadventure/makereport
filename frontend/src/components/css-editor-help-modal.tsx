import { Code, List, Modal, Stack, Text, Title } from "@mantine/core";
import { useLabels } from "../i18n/labels";

interface CssEditorHelpModalProps {
  opened: boolean;
  onClose: () => void;
}

export default function CssEditorHelpModal({ opened, onClose }: CssEditorHelpModalProps) {
  const { t, tNode } = useLabels();
  return (
    <Modal opened={opened} onClose={onClose} title={t("help.cssTitle")} size="lg">
      <Stack gap="md">
        <div>
          <Title order={6} mb={4}>
            {t("help.cssAutocompleteTitle")}
          </Title>
          <Text size="sm">{tNode("help.cssAutocompleteBody", { example: <Code>tex</Code> })}</Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            {t("help.cssFontFamilyTitle")}
          </Title>
          <Text size="sm">
            {tNode("help.cssFontFamilyBody", {
              fontFamily: <Code>font-family:</Code>,
              singleQuote: <Code>'</Code>,
              doubleQuote: <Code>"</Code>,
              open: <Code>{"{{"}</Code>,
            })}
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            {t("help.cssFormattingTitle")}
          </Title>
          <Text size="sm">
            {tNode("help.cssFormattingBody", { format: <Code>{t("editor.format")}</Code> })}
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            {t("help.pageBreakTitle")}
          </Title>
          <Text size="sm">
            {tNode("help.cssPageBreakBody", {
              pageBreakBefore: <Code>page-break-before</Code>,
              pageBreak: <Code>page-break</Code>,
              avoidBreak: <Code>avoid-break</Code>,
            })}
          </Text>
        </div>

        <div>
          <List size="sm" spacing={4}>
            <List.Item>{t("help.cssFontsNote")}</List.Item>
          </List>
        </div>
      </Stack>
    </Modal>
  );
}
