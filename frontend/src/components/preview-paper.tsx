import { Stack, Text } from "@mantine/core";
import type { ReactNode } from "react";
import { useLabels, type LabelsApi } from "../i18n/labels";
import type { PageSettings } from "../types";
import { DEFAULT_PAGE_MARGIN, roundToUnit } from "./margin-utils";
import { PageSheet, dimensionIn, pageSheet, pageUnit } from "./page-size-utils";

const CSS_COMMENT = /\/\*[\s\S]*?\*\//g;
const PAGE_RULE = /@page\b/i;

interface PreviewPaperProps {
  page?: PageSettings;
  css?: string;
  children: ReactNode;
}

// "A5 · 148 × 210 mm · Portrait", in the unit picked in Page Settings.
function sizeLine(t: LabelsApi["t"], page: PageSettings, sheet: PageSheet): string {
  const unit = pageUnit(page);
  const [width, height] = [sheet.width, sheet.height].map((side) =>
    roundToUnit(Number(dimensionIn(side, unit)), unit),
  );
  return [
    sheet.size === "Custom" ? t("settings.pageSizeCustom") : sheet.size,
    `${width} × ${height} ${unit}`,
    sheet.orientation && t(`settings.${sheet.orientation}`),
  ]
    .filter(Boolean)
    .join(" · ");
}

// Puts the preview on a sheet as large as one page, inside the page margin.
// A longer report scrolls within the sheet.
export default function PreviewPaper({ page = {}, css = "", children }: PreviewPaperProps) {
  const { t } = useLabels();
  // A template with its own @page rule lays out its pages itself.
  if (PAGE_RULE.test(css.replace(CSS_COMMENT, ""))) return children;

  const sheet = pageSheet(page);
  const { width, height } = sheet;
  const padding = page.margin?.trim() || DEFAULT_PAGE_MARGIN;

  return (
    <Stack gap="xs">
      <Text c="dimmed" size="xs" ta="center">
        {sizeLine(t, page, sheet)}
      </Text>
      <div className="preview-surface">
        <div className="preview-sheet" style={{ width, height, padding }}>
          <div className="preview-margin">{children}</div>
        </div>
      </div>
    </Stack>
  );
}
