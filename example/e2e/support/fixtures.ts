import { test as base, expect } from "@playwright/test";

// Fails any test that raised an uncaught page error, so unexpected runtime
// errors in the embedded widget surface instead of passing silently.
export const test = base.extend<{ pageErrors: Error[] }>({
  pageErrors: [
    async ({ page }, use) => {
      const errors: Error[] = [];
      page.on("pageerror", (error) => errors.push(error));
      await use(errors);
      expect(errors.map((error) => error.message)).toEqual([]);
    },
    { auto: true },
  ],
});

export { expect };
