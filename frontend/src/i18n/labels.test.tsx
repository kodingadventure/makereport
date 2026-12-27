import { render, renderHook, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it } from "vitest";
import { dictionaries } from "./dictionaries";
import { LabelsProvider, useLabels } from "./labels";

function wrapper(locale: string | undefined, labels?: Record<string, string>) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <LabelsProvider locale={locale} labels={labels}>
        {children}
      </LabelsProvider>
    );
  };
}

describe("useLabels", () => {
  it("falls back to English without a provider", () => {
    const { result } = renderHook(() => useLabels());
    expect(result.current.locale).toBe("en");
    expect(result.current.t("header.back")).toBe("Back");
  });

  it("resolves labels > exact locale > base language > en", () => {
    const originalId = dictionaries.id;
    dictionaries["id-ID"] = { "header.back": "Kembali (id-ID)" };
    dictionaries.id = {
      "header.back": "Kembali (id)",
      "header.downloadPdf": "Unduh PDF (id)",
      "header.saveReport": "Simpan (id)",
    };
    try {
      const { result } = renderHook(() => useLabels(), {
        wrapper: wrapper("id-ID", { "header.back": "Tutup" }),
      });
      expect(result.current.t("header.back")).toBe("Tutup");

      const exact = renderHook(() => useLabels(), { wrapper: wrapper("id-ID") });
      expect(exact.result.current.t("header.back")).toBe("Kembali (id-ID)");
      expect(exact.result.current.t("header.downloadPdf")).toBe("Unduh PDF (id)");
      expect(exact.result.current.t("app.title")).toBe("MakeReport Designer");
    } finally {
      delete dictionaries["id-ID"];
      dictionaries.id = originalId;
    }
  });

  it("interpolates {name} and leaves placeholders without a value untouched", () => {
    const { result } = renderHook(() => useLabels(), {
      wrapper: wrapper("en", { "header.back": "Back to {place} {missing}" }),
    });
    expect(result.current.t("header.back", { place: "list" })).toBe("Back to list {missing}");
  });

  it("tNode inserts elements at placeholders", () => {
    const { result } = renderHook(() => useLabels(), {
      wrapper: wrapper("en", { "header.back": "Use {code} now" }),
    });
    render(
      <p data-testid="out">{result.current.tNode("header.back", { code: <code>x</code> })}</p>,
    );
    expect(screen.getByTestId("out").innerHTML).toBe("Use <code>x</code> now");
  });

  it.each([undefined, "", "not a locale!!"])("falls back to en for locale %j", (locale) => {
    const { result } = renderHook(() => useLabels(), { wrapper: wrapper(locale) });
    expect(result.current.locale).toBe("en");
  });

  it("formats dates with the effective locale", () => {
    const { result } = renderHook(() => useLabels(), { wrapper: wrapper("en-US") });
    expect(result.current.formatDate("2026-03-05T12:00:00Z")).toBe(
      new Date("2026-03-05T12:00:00Z").toLocaleDateString("en-US"),
    );
  });
});
