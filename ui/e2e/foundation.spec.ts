import { expect, test } from "@playwright/test";

test("setup, login, theme, language, and logout", async ({ page }) => {
  await page.goto("/");
  await expect(page).toHaveURL(/\/setup$/);

  await page.locator("#setup-token").fill("e2e-setup-token");
  await page.locator("#setup-workspace").fill("E2E Workspace");
  await page.locator("#setup-username").fill("admin");
  await page.locator("#setup-password").fill("password123");
  await page.locator("#setup-password-confirm").fill("password123");
  await page.getByRole("button", { name: "Complete setup" }).click();

  await expect(
    page.getByRole("heading", { name: "Save your credential master key" }),
  ).toBeVisible();
  await page.getByLabel("I have saved the master key in a safe place.").check();
  await page.getByRole("button", { name: "Continue to sign in" }).click();
  await expect(page).toHaveURL(/\/login$/);

  await page.locator("#login-username").fill("admin");
  await page.locator("#login-password").fill("password123");
  await page.getByRole("button", { name: "Sign in" }).click();

  await expect(page).toHaveURL("/");
  await expect(page.getByRole("heading", { name: "Welcome to Hanabi" })).toBeVisible();

  const toggle = page.getByRole("switch", { name: "Enable dark mode" });
  await toggle.click();
  await expect(page.locator("html")).toHaveAttribute("data-bs-theme", "dark");
  await expect(page.getByRole("switch", { name: "Enable light mode" })).toBeVisible();

  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-bs-theme", "dark");

  await page.getByRole("link", { name: "Settings" }).click();
  await expect(page).toHaveURL(/\/settings$/);
  await page.getByLabel("Interface language").selectOption("id-ID");
  await expect(page.getByRole("link", { name: "Dasbor" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("lang", "id-ID");

  await page.reload();
  await expect(page.getByRole("link", { name: "Pengaturan" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-bs-theme", "dark");

  await page.getByRole("button", { name: "Keluar" }).click();
  await expect(page).toHaveURL(/\/login$/);
});
