import { Alert, Button, Group, Modal, Skeleton, Stack } from "@mantine/core";
import { usePrintInvoice } from "../hooks/use-print-invoice";

interface PrintInvoiceModalProps {
  opened: boolean;
  onClose: () => void;
  invoiceId: number;
  invoiceNumber: string;
}

export function PrintInvoiceModal({
  opened,
  onClose,
  invoiceNumber,
  invoiceId,
}: PrintInvoiceModalProps) {
  const { previewHtml, previewLoading, previewError, pdfLoading, pdfError, downloadPdf } =
    usePrintInvoice(opened, invoiceId);

  return (
    <Modal opened={opened} onClose={onClose} title={`Print ${invoiceNumber}`} size="xl">
      <Stack gap="md">
        {previewError && <Alert color="red">Failed to render preview: {previewError}</Alert>}
        {pdfError && <Alert color="red">Failed to generate PDF: {pdfError}</Alert>}

        {previewLoading && <Skeleton height={400} />}

        {!previewLoading && previewHtml && (
          <iframe
            title="Invoice preview"
            srcDoc={previewHtml}
            sandbox=""
            style={{ width: "100%", height: 500, border: "1px solid var(--mantine-color-gray-3)" }}
          />
        )}

        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            Close
          </Button>
          <Button
            onClick={() => downloadPdf(`${invoiceNumber}.pdf`)}
            loading={pdfLoading}
            disabled={previewLoading || !previewHtml}
          >
            Download PDF
          </Button>
        </Group>
      </Stack>
    </Modal>
  );
}
