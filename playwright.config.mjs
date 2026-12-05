import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "./tests/ui",
  workers: 1,
  timeout: 30000,
  use: { baseURL: "http://127.0.0.1:18088", trace: "retain-on-failure" },
  projects: [
    { name: "chromium", use: { browserName: "chromium" } },
    { name: "firefox", use: { browserName: "firefox" } },
    { name: "webkit", use: { browserName: "webkit" } },
  ],
  webServer: {
    command: "go run -tags uitest ./tests/ui/server",
    url: "http://127.0.0.1:18088/health",
    timeout: 180000,
    reuseExistingServer: false,
  },
});
