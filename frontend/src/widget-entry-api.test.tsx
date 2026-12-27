import { act } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

type Headers = Record<string, string>;
type Interceptor = (config: { headers: Headers }) => { headers: Headers };

const created = vi.hoisted(() => ({
  clients: [] as { baseURL: string; intercept: Interceptor | null }[],
}));

// Records every axios client the widget creates, in creation order, so the
// test can see which base URL and auth provider each element ended up with.
vi.mock("axios", () => ({
  default: {
    create: (config: { baseURL: string }) => {
      const entry = { baseURL: config.baseURL, intercept: null as Interceptor | null };
      created.clients.push(entry);
      return {
        interceptors: {
          request: {
            use: (fn: Interceptor) => {
              entry.intercept = fn;
            },
          },
        },
      };
    },
  },
}));

// The real App would fire requests on mount; a stub is enough to observe
// which client the element provides through context.
vi.mock("./app.tsx", () => ({ default: () => null }));

import "./widget-entry";

type AuthElement = HTMLElement & {
  authHeaderProvider?: (() => Record<string, string> | undefined | null) | null;
};

function mount(attrs: Record<string, string> = {}): AuthElement {
  const el = document.createElement("makereport-designer") as AuthElement;
  for (const [name, value] of Object.entries(attrs)) el.setAttribute(name, value);
  act(() => {
    document.body.appendChild(el);
  });
  return el;
}

function authHeadersOf(client: { intercept: Interceptor | null }): Headers {
  return client.intercept?.({ headers: {} }).headers ?? {};
}

describe("MakeReportDesignerElement per-instance API client", () => {
  const mounted: HTMLElement[] = [];

  beforeEach(() => {
    // Drops the shared default client created when client.ts was imported.
    created.clients.length = 0;
  });

  afterEach(() => {
    act(() => {
      for (const el of mounted) el.remove();
    });
    mounted.length = 0;
  });

  it("uses each element's own base-path for its API root", () => {
    mounted.push(mount({ "base-path": "/a" }), mount({ "base-path": "/b" }));

    expect(created.clients.map((c) => c.baseURL)).toEqual(["/a/api", "/b/api"]);
  });

  it("keeps each element's auth provider separate", () => {
    const first = mount();
    const second = mount();
    mounted.push(first, second);

    act(() => {
      first.authHeaderProvider = () => ({ Authorization: "A" });
      second.authHeaderProvider = () => ({ Authorization: "B" });
    });

    expect(authHeadersOf(created.clients[0])).toEqual({ Authorization: "A" });
    expect(authHeadersOf(created.clients[1])).toEqual({ Authorization: "B" });
  });

  it("applies a provider assigned before the element is connected", () => {
    const el = document.createElement("makereport-designer") as AuthElement;
    el.authHeaderProvider = () => ({ Authorization: "early" });
    act(() => {
      document.body.appendChild(el);
    });
    mounted.push(el);

    expect(authHeadersOf(created.clients[0])).toEqual({ Authorization: "early" });
  });

  it("builds a new client, keeping the provider, when base-path changes", () => {
    const el = mount({ "base-path": "/a" });
    mounted.push(el);
    act(() => {
      el.authHeaderProvider = () => ({ Authorization: "A" });
    });

    act(() => {
      el.setAttribute("base-path", "/b");
    });

    expect(created.clients.map((c) => c.baseURL)).toEqual(["/a/api", "/b/api"]);
    expect(authHeadersOf(created.clients[1])).toEqual({ Authorization: "A" });
  });
});
