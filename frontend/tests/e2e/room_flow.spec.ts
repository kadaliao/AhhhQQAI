import { test, expect } from "@playwright/test";

test("room flow loads shell", async ({ page }) => {
  const baseUrl = process.env.E2E_BASE_URL ?? "http://localhost:5173";
  await page.goto(baseUrl);
  await expect(page.getByRole("heading", { name: /multi-agent chat/i })).toBeVisible();
});
