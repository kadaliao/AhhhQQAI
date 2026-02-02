import { test, expect } from "@playwright/test";

test("admin controls pause and resume the room", async ({ page }) => {
  const baseUrl = process.env.E2E_BASE_URL ?? "http://localhost:5173";
  await page.goto(`${baseUrl}?demo=1`);

  await page.getByLabel(/role/i).selectOption("admin");
  await page.getByLabel(/topic/i).fill("Demo topic");
  await page.getByRole("button", { name: /create room/i }).click();

  const statePill = page.locator(".room-controls__state");
  await expect(statePill).toHaveText("RUNNING");

  await page.getByRole("button", { name: /pause/i }).click();
  await expect(statePill).toHaveText("PAUSED");

  await page.getByRole("button", { name: /resume/i }).click();
  await expect(statePill).toHaveText("RUNNING");
});
