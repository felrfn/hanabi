import { expect, test } from "@playwright/test";

test("setup, login, theme, language, and logout", async ({ page }) => {
  test.setTimeout(60_000);
  await page.goto("/");
  await expect(page).toHaveURL(/\/setup$/);
  await expect(page.getByRole("heading", { name: "Choose your language" })).toBeVisible();
  const languageSelect = page.locator("#setup-language");
  await languageSelect.selectOption("id-ID");
  await expect(page.getByRole("heading", { name: "Pilih bahasa" })).toBeVisible();
  await languageSelect.selectOption("en-US");
  const continueButton = page.getByRole("button", { name: "Continue" });
  await expect(continueButton).toHaveText(">");
  await continueButton.click();
  await expect(page.getByRole("heading", { name: "Set up Hanabi" })).toBeVisible();
  await page.getByRole("button", { name: "Change language" }).click();
  await expect(page.getByRole("heading", { name: "Choose your language" })).toBeVisible();
  await page.getByRole("button", { name: "Back to setup" }).click();
  await expect(page.getByRole("heading", { name: "Set up Hanabi" })).toBeVisible();

  const mediaInput = page.locator("#setup-media-root");
  const keyInput = page.locator("#setup-key-file");
  await expect(mediaInput).not.toHaveAttribute("readonly", /.*/);
  await expect(keyInput).not.toHaveAttribute("readonly", /.*/);
  const defaultMedia = await mediaInput.inputValue();
  await mediaInput.fill("/tmp/hanabi-wrong-media");
  await page.getByRole("button", { name: "Use default" }).first().click();
  await expect(mediaInput).toHaveValue(defaultMedia);
  await page.getByRole("button", { name: "Browse" }).first().click();
  await expect(page.getByRole("heading", { name: "Choose media root" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Use this folder" })).toBeEnabled();
  await page.getByRole("button", { name: "Cancel" }).click();

  await page.locator("#setup-workspace").fill("E2E Workspace");
  await page.locator("#setup-username").fill("admin");
  await page.locator("#setup-password").fill("password123");
  await page.locator("#setup-password-confirm").fill("password123");
  const completeButton = page.getByRole("button", { name: "Complete setup" });
  await expect(completeButton).toHaveText(">");
  await completeButton.click();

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
  await expect(page.getByRole("heading", { name: "Ready to work" })).toBeVisible();
  await expect(page.locator("link[rel='manifest']")).toHaveAttribute("href", "/site.webmanifest");
  await expect(page.locator(".hb-sidebar__brand-icon")).toHaveAttribute(
    "src",
    "/icons/hanabi-icon.svg",
  );

  const toggle = page.getByRole("switch", { name: "Enable dark mode" });
  await toggle.click();
  await expect(page.locator("html")).toHaveAttribute("data-bs-theme", "dark");
  await expect(page.locator(".hb-sidebar__brand-icon")).toHaveAttribute(
    "src",
    "/icons/hanabi-icon-dark.svg",
  );
  await expect(page.getByRole("switch", { name: "Enable light mode" })).toBeVisible();

  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-bs-theme", "dark");

  await page.getByRole("link", { name: "Accounts" }).click();
  await page.getByRole("link", { name: "Create account" }).first().click();
  await page.locator("#account-name").fill("Main Profile");
  await page.locator("#account-login-identifier").fill("main@example.com");
  await page.locator("#account-password").fill("defaultpass");
  await page.locator("#account-platform-x").check();
  await page.locator("#account-platform-threads").check();
  await page.getByRole("button", { name: "Save account" }).click();
  await expect(page).toHaveURL(/\/accounts\/[^/]+$/);
  await expect(page.getByRole("heading", { name: "Main Profile" })).toBeVisible();

  await page.getByRole("button", { name: "View" }).first().click();
  await page.locator("#credential-unlock-password").fill("password123");
  await page.getByRole("button", { name: "Unlock access" }).click();
  await expect(page.getByText("defaultpass")).toBeVisible();
  await page.getByRole("button", { name: "Lock now" }).click();
  await expect(page.getByText("defaultpass")).not.toBeVisible();

  await page.getByRole("link", { name: "Accounts" }).click();
  await page.getByRole("tab", { name: "Groups" }).click();
  await page.getByRole("button", { name: "Create group" }).click();
  await page.locator("#group-name").fill("Core Group");
  await page.getByLabel(/X \(Twitter\)/).check();
  await page.getByRole("button", { name: "Save group" }).click();
  await expect(page.getByText("Core Group")).toBeVisible();

  await page.getByRole("link", { name: "Links" }).click();
  await page.getByRole("button", { name: "Create link" }).click();
  await page.locator("#link-name").fill("Product page");
  await page.locator("#link-url").fill("https://example.com/product");
  await page.getByRole("button", { name: "Save link" }).click();
  await expect(page.getByText("Product page")).toBeVisible();

  await page.getByRole("link", { name: "Content", exact: true }).click();
  await page.getByRole("link", { name: "Create content" }).first().click();
  await page.locator("#content-title").fill("Launch Content");
  await page.locator("#content-caption").fill("Launch caption");
  await page.locator('input[type="file"]').setInputFiles({
    name: "pixel.png",
    mimeType: "image/png",
    buffer: Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0x0d]),
  });
  await page.getByRole("button", { name: "Upload", exact: true }).click();
  await expect(page.locator('img[alt="pixel.png"]')).toBeVisible();
  await page.getByRole("button", { name: "Save content" }).click();
  await expect(page).toHaveURL(/\/content\/[^/]+$/);
  await expect(page.getByLabel("Title")).toHaveValue("Launch Content");

  await page.getByRole("tab", { name: "Targets" }).click();
  await page.getByRole("button", { name: "Add target accounts" }).click();
  await page.getByLabel(/Core Group/).check();
  await page.getByRole("button", { name: /Add selected/ }).click();
  await expect(page.getByLabel("Title")).toHaveValue("Launch Content");
  await expect(page.getByLabel("Stage")).toHaveValue("plan");
  await page.getByLabel("Stage").selectOption("cart");
  await expect(page.getByLabel("Stage")).toHaveValue("cart");

  await page.getByRole("tab", { name: "Source" }).click();
  await page.getByRole("button", { name: "Add comment" }).click();
  await page.locator("#content-comment-body").fill("Universal note");
  await page.locator(".modal").getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Universal note")).toBeVisible();

  await page.getByRole("link", { name: "Tasks" }).click();
  await expect(page).toHaveURL(/\/tasks$/);
  const commentTask = page.locator(".hb-task-row").filter({ hasText: "Universal note" });
  await expect(commentTask).toBeVisible();
  await expect(page.locator(".hb-task-row")).toHaveCount(2);
  await commentTask.getByRole("button", { name: "Mark done" }).click();
  await page.getByRole("tab", { name: "Done" }).click();
  await expect(page.locator(".hb-task-row").filter({ hasText: "Universal note" })).toBeVisible();

  await page.getByRole("link", { name: "Content", exact: true }).click();
  await page.getByRole("tab", { name: "Ready to Post" }).click();
  await page.getByRole("link", { name: /Launch Content/ }).click();
  await expect(page.getByLabel("Title")).toHaveValue("Launch Content");
  await page.getByRole("tab", { name: "Targets" }).click();
  await page.locator(".hb-target-select").check();
  await page.getByRole("button", { name: /Bulk post selected/ }).click();
  await expect(page).toHaveURL(/\/content\/[^/]+\/posting\?targets=/);
  await expect(page.getByRole("heading", { name: "Posting session" })).toBeVisible();
  await page.getByLabel(/Caption for/).fill("Session caption");
  await page.locator("#posting-url").fill("https://social.example/post/1");
  await page.getByRole("button", { name: /Mark all done/ }).click();
  await expect(page.getByText(/marked as posted/)).toBeVisible();
  await page.getByRole("link", { name: "Back to content" }).click();
  await page.getByRole("tab", { name: "Targets" }).click();
  await page.getByRole("link", { name: "Open" }).click();
  await expect(page).toHaveURL(/\/distributions\/[^/]+$/);
  await expect(page.getByRole("heading", { name: "Publication record" })).toBeVisible();
  await expect(page.getByText("https://social.example/post/1")).toBeVisible();

  const originalDistributionURL = page.url();

  await page.getByRole("button", { name: "Add comment" }).click();
  await page.locator("#comment-body").fill("Check the product page");
  await page.getByLabel(/Product page/).check();
  await page.getByRole("button", { name: "Save comment" }).click();
  await expect(page.getByText("Check the product page")).toBeVisible();
  await page.getByRole("button", { name: "Report issue" }).click();
  await page.getByLabel(/Reason category/).selectOption({ label: "copyright" });
  await page.getByLabel(/Media: pixel.png/).check();
  await page.getByRole("button", { name: "Create case" }).click();
  await expect(page.getByText("Active moderation case")).toBeVisible();
  await page.getByRole("link", { name: "Create replacement" }).first().click();
  await expect(page).toHaveURL(/\/moderation\/cases\/[^/]+\/replacement/);
  await expect(page.getByRole("heading", { name: "Copied automatically" })).toBeVisible();
  await page.locator("#replacement-account").selectOption({ index: 1 });
  await page.locator("#replacement-caption").fill("Launch caption replacement");
  await page.getByRole("button", { name: "Add to queue" }).click();
  await expect(page).toHaveURL(/\/distributions\/[^/]+$/);
  await expect(page.getByText("Replacement for")).toBeVisible();
  await page.getByRole("button", { name: "Mark as published" }).click();
  await page.locator("#publish-url").fill("https://social.example/replacement");
  await page.getByRole("button", { name: "Save publication" }).click();
  await expect(page.getByRole("heading", { name: "Publication record" })).toBeVisible();

  await page.goto(originalDistributionURL);
  await page.getByRole("button", { name: "Report issue" }).click();
  await page.locator("#report-case-type").selectOption("comment_deleted");
  await page.getByLabel(/Reason category/).selectOption({ label: "copyright" });
  await page.getByLabel(/Comment #1/).check();
  await page.getByRole("button", { name: "Create case" }).click();
  await expect(page.getByText("Deleted by platform")).toBeVisible();
  await page.getByRole("button", { name: "Add replacement comment" }).click();
  await page.locator("#replacement-comment-body").fill("Replacement comment");
  await page.getByRole("button", { name: "Save replacement comment" }).click();
  const replacementCommentCard = page.locator(".hb-comment-card").last();
  await expect(replacementCommentCard).toContainText("Replacement comment");
  await replacementCommentCard.getByRole("button", { name: "Mark done" }).click();
  await expect(
    replacementCommentCard.locator(".hb-badge").filter({ hasText: "Done" }),
  ).toBeVisible();

  await page.getByRole("link", { name: "Moderation" }).click();
  await expect(page).toHaveURL(/\/moderation$/);
  await expect(
    page.locator(".hb-moderation-row").filter({ hasText: "Post takedown" }),
  ).toBeVisible();
  await expect(
    page.locator(".hb-moderation-row").filter({ hasText: "Comment deleted" }),
  ).toBeVisible();
  await expect(page.locator(".hb-badge--moderation-resolved")).toHaveCount(2);

  await page.getByRole("link", { name: "Accounts" }).click();
  await page.getByRole("link", { name: "Main Profile" }).click();
  await page.getByRole("button", { name: "Edit account" }).first().click();
  await page.locator("#social-status").selectOption("banned");
  await page.locator("#social-moderation-reason").selectOption({ label: "copyright" });
  await page.locator("#social-moderation-notes").fill("Account banned in test");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator(".hb-badge--banned").first()).toBeVisible();
  await expect(page.getByRole("link", { name: /Account banned/ }).first()).toBeVisible();

  await page.getByRole("link", { name: "Links" }).click();
  await page.getByRole("button", { name: "Create link" }).click();
  await page.locator("#link-name").fill("Old promo");
  await page.locator("#link-url").fill("https://example.com/old-promo");
  await page.getByRole("button", { name: "Save link" }).click();
  await page.getByRole("button", { name: "Create link" }).click();
  await page.locator("#link-name").fill("New promo");
  await page.locator("#link-url").fill("https://example.com/new-promo");
  await page.getByRole("button", { name: "Save link" }).click();

  const productLink = page.getByRole("link", { name: "Product page" });
  await productLink.click();
  await expect(page).toHaveURL(/\/links\/[^/]+$/);
  await expect(page.getByText("Check the product page").first()).toBeVisible();
  await page.getByRole("link", { name: "Back to links" }).click();

  await page.getByRole("link", { name: "Old promo" }).click();
  await page
    .locator("#replacement-link-id")
    .selectOption({ label: "New promo — https://example.com/new-promo" });
  await page.getByRole("button", { name: "Preview impact" }).click();
  await page.getByRole("button", { name: "Apply replacement" }).click();
  await expect(page.getByText(/Replacement applied:/)).toBeVisible();
  await expect(
    page.locator(".hb-page__header .hb-badge").filter({ hasText: "Archived" }),
  ).toBeVisible();
  await expect(page.locator(".hb-link-history-row").filter({ hasText: "New promo" })).toBeVisible();
  await page.getByRole("link", { name: "Back to links" }).click();

  const linkCard = page.locator(".hb-card").filter({ hasText: "Product page" });
  await expect(linkCard).toBeVisible();
  await linkCard.getByRole("button", { name: "Archive", exact: true }).click();
  await expect(page.getByText("Archived.", { exact: true })).toBeVisible();
  await expect(page.locator(".hb-card").filter({ hasText: "Product page" })).toHaveCount(0);
  await page.getByRole("link", { name: "Archive" }).click();
  await expect(page).toHaveURL(/\/archive$/);
  const archivedLinkRow = page.locator(".hb-list__row").filter({ hasText: "Product page" });
  await expect(archivedLinkRow).toBeVisible();
  await archivedLinkRow.getByRole("button", { name: "Restore" }).click();
  await expect(page.getByText("Restored.", { exact: true })).toBeVisible();
  await expect(page.locator(".hb-list__row").filter({ hasText: "Product page" })).toHaveCount(0);

  await page.getByRole("link", { name: "Links" }).click();
  const restoredLinkCard = page.locator(".hb-card").filter({ hasText: "Product page" });
  await expect(restoredLinkCard).toBeVisible();
  await restoredLinkCard.getByRole("button", { name: "Delete" }).click();
  await expect(
    page.getByText("Archived because it is still in use.", { exact: true }),
  ).toBeVisible();
  await expect(page.locator(".hb-card").filter({ hasText: "Product page" })).toHaveCount(0);
  await page.getByRole("link", { name: "Archive" }).click();
  await expect(page.locator(".hb-list__row").filter({ hasText: "Product page" })).toBeVisible();

  await page.getByRole("link", { name: "Settings" }).click();
  await expect(page).toHaveURL(/\/settings$/);
  await page.getByLabel("Interface language").selectOption("id-ID");
  await expect(page.getByRole("link", { name: "Dasbor" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("lang", "id-ID");

  await page.getByLabel("Zona waktu tampilan").selectOption("Asia/Jakarta");
  await expect(page.getByText(/Zona waktu aktif: Asia\/Jakarta/)).toBeVisible();

  await page.reload();
  await expect(page.getByRole("link", { name: "Pengaturan" })).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-bs-theme", "dark");
  await expect(page.getByLabel("Zona waktu tampilan")).toHaveValue("Asia/Jakarta");

  await page.getByRole("button", { name: "Keluar" }).click();
  await expect(page).toHaveURL(/\/login$/);
});
