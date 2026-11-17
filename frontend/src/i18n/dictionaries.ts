import { goweasyLabelsEn, type GoWeasyLabels } from "../../embed/goweasy-designer-labels";

/** Built-in dictionaries keyed by base language tag (`en`, `id`, ...). */
export const dictionaries: Record<string, Partial<GoWeasyLabels>> = {
  en: goweasyLabelsEn,
};
