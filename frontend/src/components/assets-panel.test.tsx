import { MantineProvider } from "@mantine/core";
import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ApiContext } from "../api/api-context";
import type { MakeReportAPI } from "../api/client";
import type { Asset } from "../types";
import AssetsPanel from "./assets-panel";

const HINT =
  "Click Insert to add an image where your cursor last was, in the template, header or footer. You can also type {{asset in the editor.";

const LOGO: Asset = {
  id: "logo",
  name: "logo.png",
  mimeType: "image/png",
  size: 10,
};

function renderPanel(assets: Asset[]) {
  const api = { assetContentUrl: (id: string) => `/assets/${id}` } as unknown as MakeReportAPI;
  const library = {
    assets,
    loading: false,
    error: null,
    listAssets: vi.fn(),
    uploadAsset: vi.fn(),
    deleteAsset: vi.fn(),
  };
  render(
    <MantineProvider>
      <ApiContext.Provider value={api}>
        <AssetsPanel library={library} onInsert={vi.fn()} />
      </ApiContext.Provider>
    </MantineProvider>,
  );
}

describe("AssetsPanel usage hint", () => {
  it("says how to use an image once there is one", () => {
    renderPanel([LOGO]);
    expect(screen.getByText(HINT)).toBeInTheDocument();
  });

  it("is left out while there is no image", () => {
    renderPanel([]);
    expect(screen.queryByText(HINT)).not.toBeInTheDocument();
  });
});

describe("AssetsPanel file picker", () => {
  it("offers only the types the upload accepts and says where an SVG goes", () => {
    renderPanel([]);
    const accept = document.querySelector('input[type="file"]')?.getAttribute("accept");
    expect(accept).toBe("image/png,image/jpeg,image/gif,image/webp");
    expect(screen.getByText(/image folder on the server/)).toBeInTheDocument();
  });
});

describe("AssetsPanel image card", () => {
  it("names the image its delete button removes", () => {
    renderPanel([LOGO]);
    expect(screen.getByRole("button", { name: "Delete logo.png" })).toBeInTheDocument();
  });
});
