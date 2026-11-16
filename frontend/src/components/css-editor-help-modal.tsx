import { Code, List, Modal, Stack, Text, Title } from "@mantine/core";

interface CssEditorHelpModalProps {
  opened: boolean;
  onClose: () => void;
}

export default function CssEditorHelpModal({ opened, onClose }: CssEditorHelpModalProps) {
  return (
    <Modal opened={opened} onClose={onClose} title="CSS editor help" size="lg">
      <Stack gap="md">
        <div>
          <Title order={6} mb={4}>
            Autocomplete
          </Title>
          <Text size="sm">
            Standard CSS keyword and property completion works anywhere in the editor — start typing
            a property (<Code>tex</Code>) or value and suggestions appear as you type.
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            Font family autocomplete
          </Title>
          <Text size="sm">
            Inside a <Code>font-family:</Code> declaration, typing an opening quote (<Code>'</Code>{" "}
            or <Code>"</Code>) lists your registered font families. Selecting one inserts the quoted
            family name, replacing whatever you'd typed — including a leading <Code>{"{{"}</Code> if
            you started a Handlebars expression instead.
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            Formatting
          </Title>
          <Text size="sm">
            The <Code>Format</Code> button reformats the whole stylesheet with Prettier.
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            Page break controls
          </Title>
          <Text size="sm">
            <Code>page-break-before</Code>, <Code>page-break</Code>, and <Code>avoid-break</Code>{" "}
            utility classes are already built into every template's shared CSS — apply them from the
            HTML side rather than redefining them here.
          </Text>
        </div>

        <div>
          <List size="sm" spacing={4}>
            <List.Item>
              Fonts come from what's registered in the Fonts panel — nothing shows in the dropdown
              until a font is registered there.
            </List.Item>
          </List>
        </div>
      </Stack>
    </Modal>
  );
}
