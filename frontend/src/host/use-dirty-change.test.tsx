import { renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { HostEventsContext, type HostEvents } from "./host-events";
import { useDirtyChange } from "./use-dirty-change";

function setup(initial: boolean) {
  const dirtyChange = vi.fn();
  const events: HostEvents = {
    requestClose: () => false,
    downloadPdf: () => false,
    dirtyChange,
    templateChange: () => {},
  };
  const wrapper = ({ children }: { children: ReactNode }) => (
    <HostEventsContext.Provider value={events}>{children}</HostEventsContext.Provider>
  );
  const hook = renderHook(({ dirty }) => useDirtyChange(dirty), {
    wrapper,
    initialProps: { dirty: initial },
  });
  return { dirtyChange, ...hook };
}

describe("useDirtyChange", () => {
  it("does not report the initial clean state", () => {
    const { dirtyChange } = setup(false);
    expect(dirtyChange).not.toHaveBeenCalled();
  });

  it("reports only when the value changes", () => {
    const { dirtyChange, rerender } = setup(false);
    rerender({ dirty: true });
    rerender({ dirty: true });
    rerender({ dirty: false });
    expect(dirtyChange.mock.calls).toEqual([[true], [false]]);
  });

  it("reports clean on unmount when last reported dirty", () => {
    const { dirtyChange, unmount } = setup(true);
    unmount();
    expect(dirtyChange.mock.calls).toEqual([[true], [false]]);
  });

  it("stays silent on unmount when already clean", () => {
    const { dirtyChange, unmount } = setup(false);
    unmount();
    expect(dirtyChange).not.toHaveBeenCalled();
  });
});
