import axios from "axios";
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { errorMessage } from "../format";

const INVOICE_PRINT_TEMPLATE_SLUG = "invoice-default";

function downloadBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}

async function pdfErrorMessage(err: unknown): Promise<string> {
  if (axios.isAxiosError(err) && err.response?.data instanceof Blob) {
    try {
      const { error } = JSON.parse(await err.response.data.text());
      if (typeof error === "string") return error;
    } catch {
      // Not JSON — fall through to the generic message below.
    }
  }
  return errorMessage(err);
}

interface PreviewResult {
  html: string | null;
  error: string | null;
}

export function usePrintInvoice(opened: boolean, invoiceId: number) {
  // null while the preview request is in flight (or the dialog is closed).
  const [preview, setPreview] = useState<PreviewResult | null>(null);
  const [pdfLoading, setPdfLoading] = useState(false);
  const [pdfError, setPdfError] = useState<string | null>(null);

  useEffect(() => {
    if (!opened) return;

    let cancelled = false;
    api
      .renderPreviewBySlug(INVOICE_PRINT_TEMPLATE_SLUG, { id: invoiceId })
      .then((html) => {
        if (!cancelled) setPreview({ html, error: null });
      })
      .catch((err: unknown) => {
        if (!cancelled) setPreview({ html: null, error: errorMessage(err) });
      });

    // Closing the dialog or switching invoice discards the previous results.
    return () => {
      cancelled = true;
      setPreview(null);
      setPdfError(null);
    };
  }, [opened, invoiceId]);

  const downloadPdf = async (filename: string) => {
    setPdfLoading(true);
    setPdfError(null);
    try {
      const blob = await api.renderPdfBySlug(INVOICE_PRINT_TEMPLATE_SLUG, {
        id: invoiceId,
      });
      downloadBlob(blob, filename);
    } catch (err) {
      setPdfError(await pdfErrorMessage(err));
    } finally {
      setPdfLoading(false);
    }
  };

  return {
    previewHtml: preview?.html ?? null,
    previewLoading: opened && preview === null,
    previewError: preview?.error ?? null,
    pdfLoading,
    pdfError,
    downloadPdf,
  };
}
