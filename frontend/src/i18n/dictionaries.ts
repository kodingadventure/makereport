import { makeReportLabelsEn, type MakeReportLabels } from "../../embed/makereport-designer-labels";
import { labelsId } from "./id";

/** Built-in dictionaries keyed by base language tag (`en`, `id`, ...). */
export const dictionaries: Record<string, Partial<MakeReportLabels>> = {
  en: makeReportLabelsEn,
  id: labelsId,
};
