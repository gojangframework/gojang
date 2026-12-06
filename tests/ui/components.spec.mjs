import { test, expect } from "@playwright/test";

test("independent components remain keyboard accessible after repeated HTMX swaps", async ({ page }) => {
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.setViewportSize({ width: 360, height: 800 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/test/components");

  const first = page.locator("#first-tabs");
  const second = page.locator("#second-tabs");
  const drawerOpener = page.getByRole("button", { name: "Open drawer" });
  await drawerOpener.click();
  await expect(page.getByRole("dialog", { name: "Navigation" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(drawerOpener).toBeFocused();
  await page.getByRole("button", { name: "Dismiss" }).click();
  await expect(page.getByText("Message", { exact: true })).toHaveCount(0);

  await second.getByRole("tab", { name: "Activity" }).click();
  for (let index = 0; index < 2; index++) {
    const refresh = page.getByRole("button", { name: "Refresh first tabs" });
    let release;
    const responseGate = new Promise((resolve) => { release = resolve; });
    await page.route("**/test/components/tabs", async (route) => {
      await responseGate;
      await route.continue();
    }, { times: 1 });
    try {
      await refresh.click();
      await expect(page.getByText("Loading", { exact: true })).toBeVisible();
      await expect(refresh).toBeDisabled();
      await expect(page.locator(".gj-spinner")).toHaveCSS("animation-name", "none");
    } finally {
      release();
    }
    await expect(page.getByText("Loading", { exact: true })).toBeHidden();
    await expect(refresh).toBeEnabled();
    await expect(first.getByRole("tabpanel", { name: "Details" })).toBeVisible();
    await first.getByRole("tab", { name: "Details" }).focus();
    await page.keyboard.press("ArrowRight");
    await page.keyboard.press("Enter");
    await expect(first.getByRole("tabpanel", { name: "Activity" })).toBeVisible();
    await expect(second.getByRole("tabpanel", { name: "Activity" })).toBeVisible();
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  expect(errors).toEqual([]);
});

for (const javaScriptEnabled of [true, false]) {
  test(`sign-in preserves email and destination with JavaScript ${javaScriptEnabled ? "enabled" : "disabled"}`, async ({ browser, baseURL }) => {
    const context = await browser.newContext({ javaScriptEnabled, baseURL });
    try {
      const page = await context.newPage();
      await page.goto("/login?next=%2Fposts");
      await page.getByLabel("Email").fill("ui@example.com");
      await page.getByLabel("Password").fill("incorrect");
      await page.getByRole("button", { name: "Sign in" }).click();
      await expect(page.getByRole("alert")).toContainText("Invalid email or password");
      await expect(page.getByLabel("Email")).toHaveValue("ui@example.com");
      await expect(page.getByLabel("Password")).toHaveValue("");
      await page.getByLabel("Password").fill("component-review-password");
      await page.getByRole("button", { name: "Sign in" }).click();
      await expect(page).toHaveURL(/\/posts$/);
      await expect(page.getByRole("button", { name: /new post/i })).toBeVisible();
    } finally {
      await context.close();
    }
  });
}
