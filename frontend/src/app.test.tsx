import { act } from "react";
import { MantineProvider } from "@mantine/core";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import App from "./app";

function renderApp(props: React.ComponentProps<typeof App> = {}) {
  return render(
    <MantineProvider>
      <App {...props} />
    </MantineProvider>,
  );
}

describe("App header customization", () => {
  it("shows the default title and New Report button when no props are passed", () => {
    renderApp();
    expect(screen.getByText("MakeReport Designer")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "New Report" })).toBeInTheDocument();
  });

  it("renders a custom title", () => {
    renderApp({ title: "My Reports" });
    expect(screen.getByText("My Reports")).toBeInTheDocument();
  });

  it("hides the title when title is null", () => {
    renderApp({ title: null });
    expect(screen.queryByText("MakeReport Designer")).not.toBeInTheDocument();
  });

  it("hides the New Report button when newReportButton is false", () => {
    renderApp({ newReportButton: false });
    expect(screen.queryByRole("button", { name: /new report/i })).not.toBeInTheDocument();
  });

  it("renders the New Report button with a custom label", () => {
    renderApp({ newReportButton: { children: "Add Report" } });
    expect(screen.getByRole("button", { name: "Add Report" })).toBeInTheDocument();
  });

  it("applies ButtonProps like size/color to the New Report button", () => {
    renderApp({ newReportButton: { size: "xs", color: "grape" } });
    const button = screen.getByRole("button", { name: "New Report" });
    expect(button).toHaveAttribute("data-size", "xs");
  });

  it("applies TextProps to the title", () => {
    renderApp({ title: { children: "My Reports", fw: 900 } });
    expect(screen.getByText("My Reports")).toBeInTheDocument();
  });

  it("hides the icon when icon is null", async () => {
    const { container } = renderApp({ icon: null });
    await act(async () => {});
    expect(container.querySelector("svg.tabler-icon-file-text")).not.toBeInTheDocument();
  });

  it("does not render the header row when icon, title and button are all hidden", async () => {
    const { container } = renderApp({ icon: null, title: null, newReportButton: false });
    await act(async () => {});
    expect(container.querySelector(".header-area")).not.toBeInTheDocument();
  });

  it("keeps the header row when only two of the three are hidden", async () => {
    const { container } = renderApp({ icon: null, title: null });
    await act(async () => {});
    expect(container.querySelector(".header-area")).toBeInTheDocument();
  });
});

describe("App styles/classNames customization", () => {
  it("applies styles.root and classNames.header to the right nodes", () => {
    const { container } = renderApp({
      styles: { root: { background: "red" } },
      classNames: { header: "my-custom-header" },
    });
    const root = container.querySelector(".app-container");
    expect(root).toHaveStyle({ backgroundColor: "rgb(255, 0, 0)" });
    const header = container.querySelector(".header-area");
    expect(header).toHaveClass("my-custom-header");
  });
});
