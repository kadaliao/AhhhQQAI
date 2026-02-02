import { test, expect } from "@playwright/test";

test("room flow loads shell", async ({ page }) => {
  const baseUrl = process.env.E2E_BASE_URL ?? "http://localhost:5173";
  await page.goto(`${baseUrl}?demo=1`);

  await page.getByLabel(/topic/i).fill("E2E topic");
  await page.getByRole("button", { name: /create room/i }).click();
  await expect(page.getByRole("heading", { name: /multi-agent chat/i })).toBeVisible();
});
