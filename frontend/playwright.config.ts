import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "../e2e",
  globalSetup: "../e2e/support/global-setup.ts",
  globalTeardown: "../e2e/support/global-teardown.ts",
  fullyParallel: false,
  workers: 1,
  timeout: 60_000,
  expect: {
    timeout: 10_000,
  },
  reporter: "list",
  use: {
    baseURL: "http://127.0.0.1:15173",
    browserName: "chromium",
    headless: true,
    screenshot: "only-on-failure",
    trace: "retain-on-failure",
  },
});
