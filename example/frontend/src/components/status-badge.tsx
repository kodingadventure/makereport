import { Badge } from "@mantine/core";
import type { InvoiceStatus } from "../types";

const statusColors: Record<InvoiceStatus, string> = {
  draft: "gray",
  sent: "blue",
  paid: "green",
  overdue: "red",
};

export function StatusBadge({ status }: { status: InvoiceStatus }) {
  return (
    <Badge color={statusColors[status] ?? "gray"} variant="light">
      {status}
    </Badge>
  );
}
