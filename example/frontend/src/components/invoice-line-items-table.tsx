import { ActionIcon, Button, Group, NumberInput, Table, Text, TextInput } from "@mantine/core";
import type { UseFormReturnType } from "@mantine/form";
import { IconPlus, IconTrash } from "@tabler/icons-react";
import { formatCurrency } from "../format";
import type { InvoiceFormValues } from "./invoice-form-types";

const emptyLine = { description: "", quantity: 1, unit_price: 0 };

export function LineItemsTable({ form }: { form: UseFormReturnType<InvoiceFormValues> }) {
  const addLine = () => form.insertListItem("lines", { ...emptyLine });
  const removeLine = (index: number) => form.removeListItem("lines", index);
  const subtotal = form.values.lines.reduce(
    (sum, line) => sum + line.quantity * line.unit_price,
    0,
  );

  return (
    <div>
      <Group justify="space-between" mb="xs">
        <Text fw={500}>Line items</Text>
        <Button
          leftSection={<IconPlus size={16} />}
          variant="light"
          size="xs"
          type="button"
          onClick={addLine}
        >
          Add line
        </Button>
      </Group>
      <Table>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>Description</Table.Th>
            <Table.Th w={120}>Qty</Table.Th>
            <Table.Th w={160}>Unit price</Table.Th>
            <Table.Th w={140}>Amount</Table.Th>
            <Table.Th w={40} />
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {form.values.lines.map((line, index) => (
            // Lines have no stable id until saved; index is fine since
            // rows are only ever appended/removed, never reordered.
            // eslint-disable-next-line react/no-array-index-key
            <Table.Tr key={index}>
              <Table.Td>
                <TextInput
                  placeholder="Description"
                  {...form.getInputProps(`lines.${index}.description`)}
                />
              </Table.Td>
              <Table.Td>
                <NumberInput min={0} {...form.getInputProps(`lines.${index}.quantity`)} />
              </Table.Td>
              <Table.Td>
                <NumberInput min={0} {...form.getInputProps(`lines.${index}.unit_price`)} />
              </Table.Td>
              <Table.Td>{formatCurrency(line.quantity * line.unit_price)}</Table.Td>
              <Table.Td>
                <ActionIcon
                  color="red"
                  variant="subtle"
                  onClick={() => removeLine(index)}
                  disabled={form.values.lines.length === 1}
                >
                  <IconTrash size={16} />
                </ActionIcon>
              </Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
      <Group justify="flex-end" mt="xs">
        <Text fw={500}>Subtotal: {formatCurrency(subtotal)}</Text>
      </Group>
    </div>
  );
}
