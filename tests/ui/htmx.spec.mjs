import { test, expect } from "@playwright/test";
test.beforeEach(async ({ page }) => {
  await page.goto("/posts");
  const resetStatus = await page.evaluate(async () => {
    const token = document.querySelector('meta[name="csrf-token"]').content;
    return (
      await fetch("/test/reset", {
        method: "POST",
        headers: { "X-CSRF-Token": token },
      })
    ).status;
  });
  expect(resetStatus).toBe(204);
  page.unexpectedErrors = [];
  page.on("pageerror", (error) => page.unexpectedErrors.push(error.message));
});
test.afterEach(async ({ page }) => {
  expect(page.unexpectedErrors).toEqual([]);
});
async function login(page) {
  await page.goto("/posts");
  await page.evaluate(async () => {
    const token = document.querySelector('meta[name="csrf-token"]').content;
    await fetch("/test/login", {
      method: "POST",
      headers: { "X-CSRF-Token": token },
    });
  });
  await page.reload();
}
async function createPost(page, subject) {
  await page.locator('[hx-get="/posts/new"]').click();
  await page.locator("#modal [name=subject]").fill(subject);
  await page.locator("#modal [name=body]").fill("Browser test body");
  await page.locator("#modal button[type=submit]").click();
  await expect(page.locator("#modal")).toBeEmpty();
}
test("loads pinned local library without CDN", async ({ page }) => {
  await page.goto("/posts");
  expect(await page.evaluate(() => htmx.version)).toBe("4.0.2");
  await expect(page.locator('script[src*="unpkg"]')).toHaveCount(0);
});
test("post CRUD clears editor only on success and renders empty state", async ({
  page,
}, info) => {
  await login(page);
  const title = "CRUD " + info.project.name;
  await createPost(page, title);
  const card = page.locator(".post-card").filter({ hasText: title });
  await expect(card).toHaveCount(1);
  await card.locator('[hx-get$="/edit"]').click();
  await page.locator("#modal [name=subject]").fill(title + " edited");
  await page.locator("#modal button[type=submit]").click();
  await expect(page.locator("#modal")).toBeEmpty();
  await card.locator('[hx-get$="/delete"]').click();
  await page.locator("#modal [hx-delete]").click();
  await expect(page.locator("#modal")).toBeEmpty();
  await expect(
    page.locator(".post-card").filter({ hasText: title }),
  ).toHaveCount(0);
});
test("422 preserves submitted post values and modal", async ({ page }) => {
  await login(page);
  await page.locator('[hx-get="/posts/new"]').click();
  await page.locator("#subject").fill("Keep me");
  await page.locator("#modal form").evaluate((form) => {
    form.noValidate = true;
    form.requestSubmit();
  });
  await expect(page.locator("#modal .error")).not.toHaveCount(0);
  await expect(page.locator("#subject")).toHaveValue("Keep me");
  await expect(page.locator("#modal button[type=submit]")).toBeEnabled();
});
test("HTTP errors and transport failures preserve editor", async ({ page }) => {
  await login(page);
  await page.locator('[hx-get="/posts/new"]').click();
  await page.locator("#subject").fill("Unsaved");
  for (const code of [403, 429, 500]) {
    await page.evaluate(
      (code) => htmx.ajax("GET", "/test/error/" + code, { target: "#modal" }),
      code,
    );
    await expect(page.locator("#request-errors")).toContainText(
      "Test error <escaped>",
    );
    await expect(page.locator("#subject")).toHaveValue("Unsaved");
  }
  await page.route("**/posts", (route) => route.abort(), { times: 1 });
  await page.locator("#body").fill("body");
  await page.locator("#modal button[type=submit]").click();
  await expect(page.locator("#request-errors")).toContainText(
    "could not complete",
  );
  await expect(page.locator("#modal button[type=submit]")).toBeEnabled();
});
test("DELETE requires CSRF and auth redirect remains full navigation", async ({
  page,
}) => {
  await page.goto("/posts");
  const code = await page.evaluate(
    async () =>
      (
        await fetch("/posts/invalid", {
          method: "DELETE",
          headers: { "HX-Request": "true" },
        })
      ).status,
  );
  expect(code).toBe(403);
  await page.evaluate(() =>
    htmx.ajax("GET", "/posts/new", { target: "#content" }),
  );
  await expect(page).toHaveURL(/login/);
});
test("admin drawer updates grid and count; cell morph keeps identity", async ({
  page,
}, info) => {
  await login(page);
  await createPost(page, "Admin " + info.project.name);
  await page.goto("/admin/t/post?view=grid");
  const before = await page.locator("#workspace-record-count").innerText();
  await page.locator(".sheet-action-col button").first().click();
  const subject = page.locator("#drawer-Subject");
  await subject.fill("Saved " + info.project.name);
  await page.locator("#record-drawer button[type=submit]").click();
  await expect(page.locator("#record-drawer")).toBeEmpty();
  await expect(page.locator("#workspace-record-count")).toHaveText(before);
  const input = page
    .locator("input.cell-input")
    .filter({ visible: true })
    .first();
  await input.evaluate((el) => (window.savedInput = el));
  await input.fill("Inline " + info.project.name);
  const saved = page.waitForResponse((r) => r.request().method() === "PATCH");
  await input.blur();
  await saved;
  await expect
    .poll(() => input.evaluate((el) => el === window.savedInput))
    .toBe(true);
  page.once("dialog", (dialog) => dialog.accept());
  await page.locator(".sheet-action-col button").first().click();
  await page.locator("#record-drawer [hx-delete]").click();
  await expect(page.locator("#record-drawer")).toBeEmpty();
  expect(await page.locator("#workspace-record-count").innerText()).not.toBe(
    before,
  );
});
test("recaptcha form recovers after transport failure", async ({ page }) => {
  await page.route("https://www.google.com/recaptcha/**", (route) =>
    route.fulfill({
      contentType: "text/javascript",
      body: 'window.grecaptcha={ready:fn=>fn(),execute:()=>Promise.resolve("test-token")};',
    }),
  );
  await page.goto("/forgot-password");
  await page.route("**/forgot-password", (route) =>
    route.request().method() === "POST" ? route.abort() : route.continue(),
  );
  await page.locator("[name=email]").fill("unknown@example.com");
  await page.locator("button[type=submit]").click();
  await expect(page.locator("#request-errors")).toContainText(
    "could not complete",
  );
  await expect(page.locator("button[type=submit]")).toBeEnabled();
});

test("admin validation retains values and create updates toolbar count", async ({
  page,
}, info) => {
  await login(page);
  await page.goto("/admin/t/post?view=grid");
  const before = parseInt(
    await page.locator("#workspace-record-count").innerText(),
    10,
  );
  await page.locator(".primary-toolbar-button").first().click();
  await page.locator("#drawer-Subject").fill("X".repeat(256));
  await page.locator("#drawer-Body").fill("Preserve body");
  await page.locator("#record-drawer button[type=submit]").click();
  await expect(page.locator("#record-drawer .drawer-error")).toBeVisible();
  await expect(page.locator("#drawer-Body")).toHaveValue("Preserve body");
  await expect(page.locator("#drawer-Subject")).toHaveValue("X".repeat(256));
  await page.locator("#drawer-Subject").fill("Created " + info.project.name);
  await page.locator("#record-drawer button[type=submit]").click();
  await expect(page.locator("#record-drawer")).toBeEmpty();
  await expect(page.locator("#workspace-record-count")).toHaveText(
    before + 1 + " records",
  );
});
test("duplicate submission creates one post", async ({ page }, info) => {
  await login(page);
  await page.locator('[hx-get="/posts/new"]').click();
  const subject = "Once " + info.project.name;
  await page.locator("#subject").fill(subject);
  await page.locator("#body").fill("Body");
  let writes = 0;
  page.on("request", (r) => {
    if (r.method() === "POST" && new URL(r.url()).pathname === "/posts")
      writes++;
  });
  await page.locator("#modal form").evaluate((form) => {
    form.requestSubmit();
    form.requestSubmit();
  });
  await expect(page.locator("#modal")).toBeEmpty();
  await expect(
    page.locator(".post-card").filter({ hasText: subject }),
  ).toHaveCount(1);
  expect(writes).toBe(1);
});
test("rapid admin GET changes keep newest grid state", async ({ page }) => {
  await login(page);
  await page.goto("/admin/t/post?view=grid");
  const latest = page.waitForResponse(
    (r) => r.url().includes("/grid?") && r.url().includes("per_page=100"),
  );
  await page.locator(".sheet-page-size select").evaluate((select) => {
    select.value = "20";
    select.dispatchEvent(new Event("change", { bubbles: true }));
    select.value = "100";
    select.dispatchEvent(new Event("change", { bubbles: true }));
  });
  await latest;
  await expect(page.locator(".sheet-page-size select")).toHaveValue("100");
});

test("switching admin records discards the previous editor's unsaved values", async ({
  page,
}, info) => {
  await login(page);
  const subject = "Same subject " + info.project.name;
  await createPost(page, subject);
  await createPost(page, subject);
  const cards = page.locator(".post-card").filter({ hasText: subject });
  const ids = await cards.evaluateAll((elements) =>
    elements.map((element) => element.id.slice("post-".length)),
  );
  expect(ids).toHaveLength(2);
  await page.goto("/admin/t/post?view=grid");
  const firstRow = page.locator("#record-post-" + ids[0]);
  const secondRow = page.locator("#record-post-" + ids[1]);
  await firstRow.locator(".sheet-action-col button").click();
  await page
    .locator("#drawer-Subject")
    .fill("Unsaved subject from first record");
  await page.locator("#drawer-Body").fill("Unsaved body from first record");
  // Keyboard activation also works when the drawer overlays the action column.
  await secondRow.locator(".sheet-action-col button").press("Enter");
  await expect(page.locator(".record-form")).toHaveAttribute(
    "hx-put",
    new RegExp("/records/" + ids[1] + "\\?"),
  );
  await expect(page.locator("#drawer-Subject")).toHaveValue(subject);
  await expect(page.locator("#drawer-Body")).toHaveValue("Browser test body");

  // Both create controls must also start with a fresh editor.
  for (const selector of [".primary-toolbar-button", ".add-row-button"]) {
    await page.locator("#drawer-Subject").fill("Discard this draft");
    await page.locator(selector).first().press("Enter");
    await expect(page.locator(".record-form")).toHaveAttribute(
      "hx-post",
      /\/records\?/,
    );
    await expect(page.locator("#drawer-Subject")).toHaveValue("");
    await expect(page.locator("#drawer-Body")).toHaveValue("");
  }
});

test("opening an admin drawer does not cancel a pending grid update", async ({
  page,
}, info) => {
  await login(page);
  await createPost(page, "Concurrent grid " + info.project.name);
  await page.goto("/admin/t/post?view=grid&per_page=20");
  let releaseGrid;
  let notifyGridRequested;
  const gridRequested = new Promise((resolve) => {
    notifyGridRequested = resolve;
  });
  const gridReleased = new Promise((resolve) => {
    releaseGrid = resolve;
  });
  const failedGridRequests = [];
  page.on("requestfailed", (request) => {
    if (new URL(request.url()).pathname.endsWith("/grid"))
      failedGridRequests.push(request.url());
  });
  await page.route("**/grid?**", async (route) => {
    notifyGridRequested();
    await gridReleased;
    await route.continue();
  });
  const completedGrid = page.waitForResponse((response) => {
    const url = new URL(response.url());
    return (
      url.pathname.endsWith("/grid") &&
      url.searchParams.get("per_page") === "100"
    );
  });
  try {
    await page.locator(".sheet-page-size select").selectOption("100");
    await gridRequested;
    await page.locator(".sheet-action-col button").first().press("Enter");
    await expect(page.locator("#drawer-Subject")).toBeVisible();
  } finally {
    releaseGrid();
  }
  expect((await completedGrid).status()).toBe(200);
  // This hidden value changes only when the server's grid response is applied;
  // the select's live value alone would also pass when its request was aborted.
  await expect(
    page.locator("#fields-control input[name=per_page]"),
  ).toHaveValue("100");
  await expect(page.locator("#drawer-Subject")).toBeVisible();
  expect(failedGridRequests).toEqual([]);
});

// Hold a real server response after its handler has completed, then release it
// after the user has moved on. This exercises stale responses without sleeps.
async function holdResponse(page, pattern, method, expectedStatus = 200, routeOptions) {
  let release;
  let notifyReady;
  const ready = new Promise((resolve) => {
    notifyReady = resolve;
  });
  const released = new Promise((resolve) => {
    release = resolve;
  });
  await page.evaluate((method) => {
    window.heldResponseFinished = false;
    document.addEventListener("htmx:finally:request", (event) => {
      if (event.detail.ctx.request.method === method)
        window.heldResponseFinished = true;
    });
  }, method);
  await page.route(pattern, async (route) => {
    if (route.request().method() !== method) return route.continue();
    const headers = await route.request().allHeaders();
    // Preserve the browser's loopback cookies and same-origin fetch metadata.
    headers.cookie = (await page.context().cookies())
      .map((cookie) => cookie.name + "=" + cookie.value)
      .join("; ");
    headers["sec-fetch-site"] = "same-origin";
    const response = await route.fetch({ headers });
    notifyReady(response.status());
    await released;
    await route.fulfill({ response });
  }, routeOptions);
  return {
    ready: ready.then((status) => expect(status).toBe(expectedStatus)),
    release,
    finished: () => page.waitForFunction(() => window.heldResponseFinished),
  };
}

test("late post success preserves a newly opened editor", async ({
  page,
}, info) => {
  await login(page);
  const title = "Delayed post " + info.project.name;
  const held = await holdResponse(page, "**/posts", "POST");
  try {
    await page.locator('[hx-get="/posts/new"]').click();
    await page.locator("#subject").fill(title);
    await page.locator("#body").fill("Saved body");
    await page.locator("#modal button[type=submit]").click();
    await held.ready;
    await page.locator("#modal .modal-close").click();
    await page.locator('[hx-get="/posts/new"]').click();
    await page.locator("#subject").fill("New unsaved draft");
  } finally {
    held.release();
  }
  await held.finished();
  await expect(
    page.locator(".post-card").filter({ hasText: title }),
  ).toHaveCount(1);
  await expect(page.locator("#subject")).toHaveValue("New unsaved draft");
});

test("late post validation preserves a newly opened editor", async ({
  page,
}) => {
  await login(page);
  const held = await holdResponse(page, "**/posts", "POST", 422);
  try {
    await page.locator('[hx-get="/posts/new"]').click();
    await page.locator("#subject").fill("Old invalid draft");
    await page.locator("#modal form").evaluate((form) => {
      form.noValidate = true;
      form.requestSubmit();
    });
    await held.ready;
    await page.locator("#modal .modal-close").click();
    await page.locator('[hx-get="/posts/new"]').click();
    await page.locator("#subject").fill("New valid draft");
    await page.locator("#body").fill("New body");
  } finally {
    held.release();
  }
  await held.finished();
  await expect(page.locator("#subject")).toHaveValue("New valid draft");
  await expect(page.locator("#body")).toHaveValue("New body");
  await expect(page.locator("#modal .error")).toHaveCount(0);
});

test("closing the drawer ignores a pending drawer response", async ({
  page,
}, info) => {
  await login(page);
  await createPost(page, "Close drawer " + info.project.name);
  await page.goto("/admin/t/post?view=grid");
  await page.locator(".sheet-action-col button").first().click();
  const held = await holdResponse(page, "**/records/new?**", "GET");
  try {
    await page.locator(".primary-toolbar-button").first().press("Enter");
    await held.ready;
    await page.locator(".drawer-close").click();
  } finally {
    held.release();
  }
  await held.finished();
  await expect(page.locator("#record-drawer")).toBeEmpty();
});

test("late admin success refreshes the grid without closing another record", async ({
  page,
}, info) => {
  await login(page);
  const title = "Delayed admin " + info.project.name;
  await createPost(page, title + " A");
  await createPost(page, title + " B");
  const ids = await page
    .locator(".post-card")
    .filter({ hasText: title })
    .evaluateAll((cards) => cards.map((card) => card.id.slice(5)));
  await page.goto("/admin/t/post?view=grid");
  await page
    .locator("#record-post-" + ids[0] + " .sheet-action-col button")
    .click();
  const held = await holdResponse(page, "**/records/*?**", "PUT");
  try {
    await page.locator("#drawer-Subject").fill(title + " saved");
    await page.locator("#record-drawer button[type=submit]").click();
    await held.ready;
    await page
      .locator("#record-post-" + ids[1] + " .sheet-action-col button")
      .press("Enter");
    await expect(page.locator(".record-form")).toHaveAttribute(
      "hx-put",
      new RegExp("/records/" + ids[1]),
    );
    await page.locator("#drawer-Subject").fill("Keep the new editor");
  } finally {
    held.release();
  }
  await held.finished();
  await expect(
    page.locator("#cell-post-" + ids[0] + "-Subject input"),
  ).toHaveValue(title + " saved");
  await expect(page.locator("#drawer-Subject")).toHaveValue(
    "Keep the new editor",
  );
});

test("drawer saves retain grid changes made after opening the editor", async ({
  page,
}, info) => {
  await login(page);
  await createPost(page, "Grid state " + info.project.name);
  await page.goto("/admin/t/post?view=grid&per_page=20");
  await page.locator(".sheet-action-col button").first().click();
  await page.locator(".sheet-page-size select").selectOption("100");
  await expect(
    page.locator("#fields-control input[name=per_page]"),
  ).toHaveValue("100");
  await page
    .locator("#drawer-Subject")
    .fill("Saved with current grid state " + info.project.name);
  await page.locator("#record-drawer button[type=submit]").click();
  await expect(page.locator("#record-drawer")).toBeEmpty();
  await expect(
    page.locator("#fields-control input[name=per_page]"),
  ).toHaveValue("100");
});

test("a late drawer save preserves the new grid page size and refreshed data", async ({
  page,
}) => {
  await login(page);
  await createPost(page, "Before the overlapping save");
  await page.goto("/admin/t/post?view=grid&per_page=20");
  await page.locator(".sheet-action-col button").first().click();
  await page.locator("#drawer-Subject").fill("After the overlapping save");

  const held = await holdResponse(page, "**/records/*?**", "PUT");
  try {
    await page.locator("#record-drawer button[type=submit]").click();
    await held.ready;
    await page.locator(".sheet-page-size select").selectOption("100");
    await expect(
      page.locator("#fields-control input[name=per_page]"),
    ).toHaveValue("100");
  } finally {
    held.release();
  }
  await held.finished();
  await expect(page.locator("#record-drawer")).toBeEmpty();
  await expect(
    page.locator("#fields-control input[name=per_page]"),
  ).toHaveValue("100");
  await expect(
    page.locator("#workspace-grid input[value='After the overlapping save']"),
  ).toBeVisible();
});

test("a drawer save refreshes a grid read that started before the write", async ({
  page,
}) => {
  await login(page);
  await createPost(page, "Before the pending grid read");
  await page.goto("/admin/t/post?view=grid&per_page=20");
  await page.locator(".sheet-action-col button").first().click();
  await page.locator("#drawer-Subject").fill("After the pending grid read");

  const pattern = "**/admin/t/post/grid?**";
  const held = await holdResponse(page, pattern, "GET", 200, { times: 1 });
  try {
    await page.locator(".sheet-page-size select").selectOption("100");
    await held.ready;
    await page.locator("#record-drawer button[type=submit]").click();
    await expect(page.locator("#record-drawer")).toBeEmpty();
    await expect(
      page.locator("#fields-control input[name=per_page]"),
    ).toHaveValue("100");
    await expect(
      page.locator("#workspace-grid input[value='After the pending grid read']"),
    ).toBeVisible();
  } finally {
    held.release();
  }
});

test("filtering updates the admin toolbar record count", async ({
  page,
}, info) => {
  await login(page);
  const title = "Count matching " + info.project.name;
  await createPost(page, title);
  await page.goto("/admin/t/post?view=grid");
  await page.locator("#filter-control summary").click();
  await page.locator("[name=filter_field]").selectOption("Subject");
  await page.locator("[name=filter_op]").selectOption("equals");
  await page.locator("[name=filter_value]").fill(title);
  await page.locator("#filter-control button[type=submit]").click();
  await expect(page.locator(".sheet-page-status")).toContainText("1 records");
  await expect(page.locator("#workspace-record-count")).toHaveText("1 records");
});

test("admin record search combines with filters and survives a drawer save", async ({ page }) => {
  await login(page);
  await createPost(page, "Release notes");
  await createPost(page, "Release checklist");
  await createPost(page, "Unrelated post");
  await page.goto("/admin/t/post?view=grid");

  await page.locator("#search-control summary").click();
  await page.getByRole("searchbox", { name: "Search records" }).fill("RELEASE");
  await page.locator("#search-control button[type=submit]").click();
  await expect(page.locator("#workspace-record-count")).toHaveText("2 records");

  await page.locator("#filter-control summary").click();
  await page.locator("[name=filter_field]").selectOption("Subject");
  await page.locator("[name=filter_value]").fill("notes");
  await page.locator("#filter-control button[type=submit]").click();
  await expect(page.locator("#workspace-record-count")).toHaveText("1 records");
  await expect(page.locator("#search-control [name=q]")).toHaveValue("RELEASE");

  await page.locator(".sheet-action-col button").click();
  await page.locator("#drawer-Subject").fill("Archived notes");
  await page.locator("#record-drawer button[type=submit]").click();
  await expect(page.locator("#record-drawer")).toBeEmpty();
  await expect(page.locator("#workspace-record-count")).toHaveText("0 records");

  await page.locator("#search-control summary").click();
  await page.locator("#search-control").getByRole("link", { name: "Clear" }).click();
  await expect(page.locator("#workspace-record-count")).toHaveText("1 records");
  await expect(page.locator("#workspace-grid input[value='Archived notes']")).toBeVisible();
});

test("deleting the last row on a page returns to a populated page", async ({
  page,
}, info) => {
  await login(page);
  const prefix = "Pagination boundary " + info.project.name;
  const statuses = await page.evaluate(async (prefix) => {
    const token = document.querySelector('meta[name="csrf-token"]').content;
    const statuses = [];
    for (let i = 0; i < 21; i++) {
      const response = await fetch("/posts", {
        method: "POST",
        headers: {
          "HX-Request": "true",
          "X-CSRF-Token": token,
          "Content-Type": "application/x-www-form-urlencoded",
        },
        body: new URLSearchParams({
          subject: prefix + " " + i,
          body: "Boundary test body",
        }),
      });
      statuses.push(response.status);
    }
    return statuses;
  }, prefix);
  expect(statuses).toEqual(Array(21).fill(200));
  await page.goto(
    "/admin/t/post?view=grid&per_page=20&page=2&filter_field=Subject&filter_op=contains&filter_value=" +
      encodeURIComponent(prefix),
  );
  await expect(page.locator(".sheet-action-col button")).toHaveCount(1);
  await page.locator(".sheet-action-col button").click();
  page.once("dialog", (dialog) => dialog.accept());
  await page.locator("#record-drawer [hx-delete]").click();
  await expect(page.locator("#record-drawer")).toBeEmpty();
  await expect(page.locator(".sheet-page-status")).toContainText("Page 1 of 1");
  await expect(page.locator(".sheet-action-col button")).toHaveCount(20);
});

test("browser back and forward keep local HTMX interactions working", async ({
  page,
}, info) => {
  await login(page);
  await page.goto("/admin/t/post?view=grid");
  await page.goBack();
  await expect(page).toHaveURL(/\/posts$/);
  await createPost(page, "After back " + info.project.name);
  await page.goForward();
  await expect(page).toHaveURL(/\/admin\/t\/post/);
  await page.locator(".primary-toolbar-button").first().click();
  await expect(page.locator("#drawer-Subject")).toBeVisible();
});

test("inline validation can be corrected and rapid edits persist the latest value", async ({
  page,
}, info) => {
  await login(page);
  const title = "Inline sequence " + info.project.name;
  await createPost(page, title);
  const id = await page
    .locator(".post-card")
    .filter({ hasText: title })
    .getAttribute("id");
  await page.goto("/admin/t/post?view=grid");
  const cell = page.locator("#cell-" + id + "-Subject");
  const input = cell.locator("input");
  await input.fill("X".repeat(256));
  await input.blur();
  await expect(cell.locator(".cell-error")).toBeVisible();
  await expect(input).toHaveValue("X".repeat(256));
  const lastSaved = page.waitForResponse(
    (response) =>
      response.request().method() === "PATCH" &&
      new URLSearchParams(response.request().postData()).get("value") ===
        "Latest edit",
  );
  await input.evaluate((input) => {
    for (const value of ["First edit", "Second edit", "Latest edit"]) {
      input.value = value;
      input.form.requestSubmit();
    }
  });
  await lastSaved;
  await expect(cell.locator(".cell-error")).toHaveCount(0);
  await expect(input).toHaveValue("Latest edit");
  await page.reload();
  await expect(cell.locator("input")).toHaveValue("Latest edit");
});
