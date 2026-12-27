import { Anchor, Code, List, Modal, Stack, Text, Title } from "@mantine/core";
import { Fragment } from "react";
import { useLabels } from "../i18n/labels";

interface TemplateEditorHelpModalProps {
  opened: boolean;
  onClose: () => void;
}

function codeList(items: string[]) {
  return items.map((item, index) => (
    <Fragment key={item}>
      {index > 0 && ", "}
      <Code>{item}</Code>
    </Fragment>
  ));
}

export default function TemplateEditorHelpModal({ opened, onClose }: TemplateEditorHelpModalProps) {
  const { t, tNode } = useLabels();
  return (
    <Modal opened={opened} onClose={onClose} title={t("help.templateTitle")} size="lg">
      <Stack gap="md">
        <div>
          <Title order={6} mb={4}>
            {t("help.templateDataShapeTitle")}
          </Title>
          <Text size="sm">
            {tNode("help.templateDataShapeBody", {
              rows: <Code>rows</Code>,
              eachRows: <Code>{"{{#each rows}}"}</Code>,
              this: <Code>{"{{this}}"}</Code>,
              index: <Code>{"{{@index}}"}</Code>,
              first: <Code>{"{{@first}}"}</Code>,
              last: <Code>{"{{@last}}"}</Code>,
            })}
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            {t("help.templateAssetsTitle")}
          </Title>
          <Text size="sm">
            {tNode("help.templateAssetsBody", {
              open: <Code>{"{{"}</Code>,
              img: <Code>{'<img src="{{asset "id"}}">'}</Code>,
              fields: <Code>Fields</Code>,
              assets: <Code>Assets</Code>,
            })}
          </Text>
        </div>

        <div>
          <Title order={6} mb={4}>
            {t("help.templateHelpersTitle")}
          </Title>
          <List size="sm" spacing={4}>
            <List.Item>
              {tNode("help.templateHelpersString", {
                helpers: codeList(["uppercase", "lowercase", "trim", "concat", "substr", "split"]),
              })}
            </List.Item>
            <List.Item>
              {tNode("help.templateHelpersNumber", {
                helpers: codeList([
                  "add",
                  "subtract",
                  "multiply",
                  "divide",
                  "round",
                  'formatNumber value decimals=2 locale="id"',
                ]),
              })}
            </List.Item>
            <List.Item>
              {tNode("help.templateHelpersDate", {
                helpers: codeList(['formatDate value "DD/MM/YYYY"', "parseDate"]),
              })}
            </List.Item>
            <List.Item>
              {tNode("help.templateHelpersAggregate", {
                helpers: codeList(['sum items field="amount"', "avg", "min", "max", "count"]),
              })}
            </List.Item>
            <List.Item>
              {tNode("help.templateHelpersComparison", {
                helpers: codeList(["eq", "gt", "gte", "lt", "lte"]),
                example: <Code>{"{{#if (eq a b)}}"}</Code>,
              })}
            </List.Item>
          </List>
        </div>

        <div>
          <Title order={6} mb={4}>
            {t("help.pageBreakTitle")}
          </Title>
          <Text size="sm" mb={8}>
            {t("help.templatePageBreakIntro")}
          </Text>
          <List size="sm" spacing={4} mb={8}>
            <List.Item>
              {tNode("help.templatePageBreakBefore", { name: <Code>page-break-before</Code> })}
            </List.Item>
            <List.Item>
              {tNode("help.templatePageBreakAfter", { name: <Code>page-break</Code> })}
            </List.Item>
            <List.Item>
              {tNode("help.templateAvoidBreak", { name: <Code>avoid-break</Code> })}
            </List.Item>
          </List>
          <Text size="sm" fw={600} mb={4}>
            {t("help.templateBreakBetweenTitle")}
          </Text>
          <Code block mb={8}>
            {"{{#each rows}}\n" +
              '  {{#unless @first}}<div class="page-break-before"></div>{{/unless}}\n' +
              '  <div class="item">{{name}}</div>\n' +
              "{{/each}}"}
          </Code>
          <Text size="sm" fw={600} mb={4}>
            {t("help.templateKeepFirstTitle")}
          </Text>
          <Code block>
            {"{{#each rows}}\n" +
              '  <div class="item {{#if @first}}avoid-break{{/if}}">{{name}}</div>\n' +
              "{{/each}}"}
          </Code>
        </div>

        <Text size="xs" c="dimmed">
          {tNode("help.templateReadmeNote", {
            readme: (
              <Anchor
                href="https://github.com/kodingadventure/makereport/blob/main/docs/guide/templates-reference.md"
                target="_blank"
                rel="noreferrer"
              >
                templates-reference.md
              </Anchor>
            ),
          })}
        </Text>
      </Stack>
    </Modal>
  );
}
