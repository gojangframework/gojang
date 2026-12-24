import { expect, test } from "@playwright/test";

const path = "/test/components/additions";

test("forms submit option IDs, preserve uncommitted tags and reset after an HTMX swap", async ({ page }) => {
    await page.goto(path);
    const owner = page.getByRole("combobox", { name: "Owner" });
    const tags = page.getByRole("textbox", { name: "Tags" });
    const range = page.getByRole("slider", { name: "Count" });
    const formData = () => page.locator("#added-form").evaluate((form) => Object.fromEntries(new FormData(form)));

    await expect(owner).toHaveValue("Mina Park");
    await owner.fill("sam");
    await owner.press("ArrowDown");
    await expect(page.getByRole("option", { name: "Sam Rivera" })).toBeVisible();
    await owner.press("Enter");
    await expect(owner).toHaveValue("Sam Rivera");
    await tags.fill("htmx");
    await tags.press("Enter");
    await tags.fill("forms");
    await range.press("ArrowRight");
    await expect(page.locator("output")).toHaveText("7");
    await expect.poll(async () => {
        const data = await formData();
        return [data.owner, data.tags, data.count];
    }).toEqual(["sam", "go\nhtmx\nforms", "7"]);
    await page.getByRole("button", { name: "Remove tag htmx" }).click();
    await expect.poll(async () => (await formData()).tags).toBe("go\nforms");

    await page.getByRole("button", { name: "Replace owner" }).click();
    await expect(owner).toHaveValue("Mina Park");
    await owner.fill("missing");
    await expect(page.getByText("No matching options")).toBeVisible();
    await owner.press("Escape");
    await expect(owner).toHaveValue("Mina Park");
    await owner.fill("sam");
    await owner.press("ArrowDown");
    await owner.press("Enter");
    await page.getByRole("button", { name: "Reset" }).click();
    await expect(owner).toHaveValue("Mina Park");
    await expect(tags).toHaveValue("");
    await expect(page.locator("output")).toHaveText("6");
    await expect.poll(async () => (await formData()).tags).toBe("go");
});

test("date, dropzone, OTP and rating use native form values", async ({ page }) => {
    await page.goto(path);
    await page.getByLabel("Date", { exact: true }).fill("2027-01-12");
    await page.getByLabel("Code", { exact: true }).fill("012345");
    await page.getByRole("radio", { name: "Two" }).check();
    await page.locator(".gj-dropzone").evaluate((zone) => {
        const dataTransfer = new DataTransfer();
        dataTransfer.items.add(new File(["notes"], "notes.txt", { type: "text/plain" }));
        dataTransfer.items.add(new File(["other"], "other.csv", { type: "text/csv" }));
        zone.dispatchEvent(new DragEvent("drop", { bubbles: true, cancelable: true, dataTransfer }));
    });
    const values = await page.locator("#added-form").evaluate((form) => {
        const data = new FormData(form);
        return [data.get("date"), data.get("code"), data.get("rating"), data.getAll("files").map((file) => file.name)];
    });
    expect(values).toEqual(["2027-01-12", "012345", "2", ["notes.txt"]]);
});

test("native popover, carousel and command palette support keyboard and focus", async ({ page }) => {
    await page.goto(path);
    const popover = page.getByRole("button", { name: "Show details" });
    await popover.click();
    await expect(page.getByText("Popover content")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByText("Popover content")).toBeHidden();
    await page.getByRole("button", { name: "Next" }).click();
    await expect(page.locator("#test-carousel").getByText("Second guide")).toBeVisible();
    await expect(page.locator("#test-carousel").getByText("First guide")).toBeHidden();

    const opener = page.getByRole("button", { name: "Open commands" });
    await page.keyboard.press("Control+k");
    const palette = page.getByRole("dialog", { name: "Commands" });
    const search = palette.getByRole("searchbox", { name: "Find action" });
    await expect(search).toBeFocused();
    await search.fill("second");
    await search.press("ArrowDown");
    await expect(palette.getByRole("link", { name: "Second guide" })).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(palette).toBeHidden();
    await expect(opener).toBeFocused();
    await opener.click();
    await search.press("Enter");
    await expect(page).toHaveURL(/#second$/);
    await expect(palette).toBeHidden();
});

test("copy button reports the clipboard operation", async ({ page }) => {
    await page.addInitScript(() => {
        Object.defineProperty(navigator, "clipboard", {
            value: { writeText: (value) => { window.copiedText = value; return Promise.resolve(); } },
        });
    });
    await page.goto(path);
    await page.getByRole("button", { name: "Copy reference" }).click();
    await expect(page.getByText("Copied", { exact: true })).toBeVisible();
    expect(await page.evaluate(() => window.copiedText)).toBe("POST-1042");
});

test("combobox, tags and carousel retain readable defaults with scripts blocked", async ({ page }) => {
    await page.route("**/*.js", (route) => route.abort());
    await page.goto(path);
    await expect(page.getByRole("combobox", { name: "Owner" })).toHaveValue("mina");
    await expect(page.getByRole("textbox", { name: "Tags" })).toHaveValue("go");
    await expect(page.locator("#test-carousel").getByText("Second guide")).toBeVisible();
});
