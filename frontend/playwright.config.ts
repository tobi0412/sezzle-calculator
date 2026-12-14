import { defineConfig } from "@playwright/test";
const external = process.env.CALCULATOR_URL;
export default defineConfig({
  testDir: "./e2e",
  use: {
    baseURL: external ?? "http://127.0.0.1:18781",
    channel: process.env.PLAYWRIGHT_CHANNEL,
  },
  webServer: external
    ? undefined
    : {
        command:
          "npm run build && cd ../backend && go run ./cmd/server -addr 127.0.0.1:18781",
        url: "http://127.0.0.1:18781",
        reuseExistingServer: false,
      },
});
