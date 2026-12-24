import { test, expect } from "@playwright/test";

test("role changes refresh an existing session and enforce read-only admin access", async ({ page, browser, baseURL }) => {
  test.setTimeout(90000);
  const viewer = await browser.newContext({ baseURL });
  try {
    const other = await viewer.newPage();
    for (const [tab, email] of [[page, "ui@example.com"], [other, "viewer@example.com"]]) {
      await tab.goto("/login?next=%2Fposts");
      await tab.getByLabel("Email").fill(email);
      await tab.getByLabel("Password").fill("component-review-password");
      await tab.getByRole("button", { name: "Sign in" }).click();
      await expect(tab).toHaveURL(/\/posts$/);
    }
    await page.goto("/admin/access");
    await page.getByLabel("Name", { exact: true }).fill("Post reader");
    await page.getByLabel("admin.access").check();
    await page.getByLabel("posts.view").check();
    await page.getByRole("button", { name: "Create role" }).click();
    await expect(page.getByRole("heading", { name: "Post reader" })).toBeVisible();
    await page.getByLabel("Account").selectOption({ label: "viewer@example.com" });
    await page.getByRole("button", { name: "Review access" }).click();
    await page.getByRole("button", { name: "Assign Post reader" }).click();
    await expect(page.getByRole("button", { name: "Revoke Post reader" })).toBeVisible();
    // Membership grants post creation independently of the reviewer role.
    await expect(page.getByText(/posts.create, /)).toBeVisible();
    await page.getByRole("button", { name: "Revoke Member", exact: true }).click();
    await expect(page.getByRole("button", { name: "Assign Member", exact: true })).toBeVisible();
    const grid = "/admin/t/post?view=grid";
    expect((await other.goto(grid)).status()).toBe(200);
    await expect(other.locator(".sheet-table")).toBeVisible();
    await expect(other.locator('[href="/admin/t/user"], [hx-get*="/records/new"], [hx-patch]')).toHaveCount(0);
    expect((await other.request.get("/admin/t/user/grid")).status()).toBe(404);
    await page.getByRole("button", { name: "Revoke Post reader" }).click();
    await expect(page.getByRole("button", { name: "Assign Post reader" })).toBeVisible();
    expect((await other.request.get(grid, { maxRedirects: 0 })).status()).toBe(303);
    await page.getByRole("button", { name: "Assign Member", exact: true }).click();
    await page.getByRole("link", { name: "Post reader" }).click();
    await page.getByRole("button", { name: "Delete unassigned role" }).click();
    await expect(page.getByRole("link", { name: "Post reader" })).toHaveCount(0);
  } finally {
    await viewer.close();
  }
});
