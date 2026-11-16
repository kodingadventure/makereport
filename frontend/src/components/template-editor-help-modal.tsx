import { Anchor, Code, List, Modal, Stack, Text, Title } from "@mantine/core";

interface TemplateEditorHelpModalProps {
  opened: boolean;
  onClose: () => void;
}

export default function TemplateEditorHelpModal({ opened, onClose }: TemplateEditorHelpModalProps) {
  return (
    <Modal opened={opened} onClose={onClose} title="HTML template help" size="lg">
      <Stack gap="md">
        <div>
          <Title order={6} mb={4}>
            Data shape
          </Title>
          <Text size="sm">
            Array-shaped data is exposed as <Code>rows</Code> — iterate with{" "}
            <Code>{"{{#each rows}}"}</Code>. Inside the loop, use <Code>{"{{this}}"}</Code> for the
            row value, <Code>{"{{@index}}"}</Code>/<Code>{"{{@first}}"}</Code>/
            <Code>{"{{@last}}"}</Code> for loop position, and any field name for that row's fields.
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            Inserting assets
          </Title>
          <Text size="sm">
            Typing <Code>{"{{"}</Code> also lists your registered assets alongside schema fields.
            Picking one inserts a ready-to-render <Code>{'<img src="{{asset "id"}}">'}</Code> in one
            step. If a field and an asset happen to share a name, the dropdown groups them under
            separate <Code>Fields</Code> / <Code>Assets</Code> section headers so it's always clear
            which one you're picking.
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            Built-in helpers
          </Title>
          <List size="sm" spacing={4}>
            <List.Item>
              String: <Code>uppercase</Code>, <Code>lowercase</Code>, <Code>trim</Code>,{" "}
              <Code>concat</Code>, <Code>substr</Code>, <Code>split</Code>
            </List.Item>
            <List.Item>
              Number: <Code>add</Code>, <Code>subtract</Code>, <Code>multiply</Code>,{" "}
              <Code>divide</Code>, <Code>round</Code>,{" "}
              <Code>{'formatNumber value decimals=2 locale="id"'}</Code>
            </List.Item>
            <List.Item>
              Date: <Code>{'formatDate value "DD/MM/YYYY"'}</Code>, <Code>parseDate</Code>
            </List.Item>
            <List.Item>
              Aggregate: <Code>{'sum items field="amount"'}</Code>, <Code>avg</Code>,{" "}
              <Code>min</Code>, <Code>max</Code>, <Code>count</Code>
            </List.Item>
            <List.Item>
              Comparison: <Code>eq</Code>, <Code>gt</Code>, <Code>gte</Code>, <Code>lt</Code>,{" "}
              <Code>lte</Code> — usable inline or in <Code>{"{{#if (eq a b)}}"}</Code>
            </List.Item>
          </List>
        </div>

        <div>
          <Title order={6} mb={4}>
            Page break controls
          </Title>
          <Text size="sm" mb={8}>
            No dedicated config — use plain Handlebars plus these CSS utility classes, already built
            into every template's shared CSS:
          </Text>
          <List size="sm" spacing={4} mb={8}>
            <List.Item>
              <Code>page-break-before</Code> — force a break before an element
            </List.Item>
            <List.Item>
              <Code>page-break</Code> — force a break after an element
            </List.Item>
            <List.Item>
              <Code>avoid-break</Code> — keep an element from splitting across pages
            </List.Item>
          </List>
          <Text size="sm" fw={600} mb={4}>
            Break between repeated items, skipping the first:
          </Text>
          <Code block mb={8}>
            {"{{#each rows}}\n" +
              '  {{#unless @first}}<div class="page-break-before"></div>{{/unless}}\n' +
              '  <div class="item">{{name}}</div>\n' +
              "{{/each}}"}
          </Code>
          <Text size="sm" fw={600} mb={4}>
            Keep the first item from splitting:
          </Text>
          <Code block>
            {"{{#each rows}}\n" +
              '  <div class="item {{#if @first}}avoid-break{{/if}}">{{name}}</div>\n' +
              "{{/each}}"}
          </Code>
        </div>

        <Text size="xs" c="dimmed">
          See the full authoring reference in{" "}
          <Anchor
            href="https://github.com/kodingadventure/goweasy#handlebars-authoring-reference"
            target="_blank"
            rel="noreferrer"
          >
            README.md
          </Anchor>
          .
        </Text>
      </Stack>
    </Modal>
  );
}
