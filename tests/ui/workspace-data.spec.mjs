import { test, expect } from '@playwright/test';

test.beforeEach(async ({page}) => {
  await page.goto('/posts');
  await page.evaluate(async () => {
    const token = document.querySelector('meta[name="csrf-token"]').content;
    for (const path of ['/test/reset','/test/login']) {
      const response = await fetch(path,{method:'POST',headers:{'X-CSRF-Token':token}});
      if (!response.ok) throw Error(path + ': ' + response.status);
    }
  });
  await page.goto('/admin/t/post?view=grid');
});

async function importPosts(page, data) {
  await page.locator('#import-control summary').click();
  await page.locator('#import-control input[type=file]').setInputFiles({name:'posts.csv',mimeType:'text/csv',buffer:Buffer.from(data)});
  await page.getByRole('button',{name:'Validate and preview'}).click();
  await expect(page.getByRole('heading',{name:'Review import'})).toBeVisible();
  await page.getByRole('button',{name:'Confirm import'}).click();
  await expect(page.getByRole('heading',{name:'Operation complete'})).toBeVisible();
  await page.getByRole('link',{name:'Return to grid'}).click();
}
test('imports posts, filters, persists a view, exports and bulk edits/deletes', async ({page})=>{
  await importPosts(page,'Subject,Body\nAlpha one,Keep\nAlpha two,Other\nBeta,Keep\n');
  await expect(page.locator('#workspace-record-count')).toHaveText('3 records');
  await page.locator('#fields-control summary').click();
  await page.getByRole('button',{name:'Move Subject left'}).click();
  await expect(page.locator('.sheet-table th .field-pill').first()).toHaveText('Subject');
  await page.locator('#advanced-filter-control summary').click();
  let conditions=page.locator('[data-conditions] [data-condition]');
  await conditions.nth(0).locator('[name=adv_field]').selectOption('Subject');
  await conditions.nth(0).locator('[name=adv_op]').selectOption('starts');
  await conditions.nth(0).locator('[name=adv_value]').fill('Alpha');
  await page.getByRole('button',{name:'+ Add condition'}).click();
  await conditions.nth(1).locator('[name=adv_field]').selectOption('Body');
  await conditions.nth(1).locator('[name=adv_op]').selectOption('eq');
  await conditions.nth(1).locator('[name=adv_value]').fill('Keep');
  await page.getByRole('button',{name:'Apply filters'}).click();
  await expect(page.locator('#workspace-record-count')).toHaveText('1 records');
  await expect(page.locator('.sheet-table input[id$=-Subject]')).toHaveValue('Alpha one');
  await expect(page.locator('.sheet-table input[id$=-Subject]')).toHaveCount(1);
  await page.locator('#saved-views-control summary').click();
  await page.getByRole('textbox',{name:'New view name'}).fill('Alpha only '+Date.now());
  await page.getByRole('button',{name:'Save current view'}).click();
  await page.locator('#saved-views-control summary').click();
  await expect(page.locator('.saved-view-row').first()).toBeVisible();
  await page.locator('.saved-view-row').first().locator('a').click();
  await expect(page.locator('#workspace-record-count')).toHaveText('1 records');
  await expect(page.locator('.sheet-table th .field-pill').first()).toHaveText('Subject');
  await page.locator('#export-control summary').click();
  const downloadPromise=page.waitForEvent('download');
  await page.getByRole('button',{name:'Download CSV'}).click();
  const download=await downloadPromise;
  expect(download.suggestedFilename()).toBe('post.csv');
  await page.locator('#export-control summary').click();
  await page.getByRole('checkbox',{name:'Select all records on page'}).check();
  await page.locator('#workspace-batch [name=action]').selectOption('update');
  await page.locator('#workspace-batch [name=field]').selectOption('Subject');
  await page.getByRole('textbox',{name:'Bulk value'}).fill('Changed');
  await page.getByRole('button',{name:'Review action'}).click();
  await expect(page.getByRole('heading',{name:'Review update'})).toBeVisible();
  await page.getByRole('button',{name:'Confirm update'}).click();
  await expect(page.getByRole('heading',{name:'Operation complete'})).toBeVisible();
  await page.goto('/admin/t/post?view=grid');
  await expect(page.locator('.sheet-table input[id$=-Subject][value=Changed]')).toHaveCount(1);
  await page.getByRole('checkbox',{name:'Select all records on page'}).check();
  await page.locator('#workspace-batch [name=action]').selectOption('delete');
  await page.getByRole('button',{name:'Review action'}).click();
  await page.getByRole('button',{name:'Confirm delete'}).click();
  await page.getByRole('link',{name:'Return to grid'}).click();
  await expect(page.locator('#workspace-record-count')).toHaveText('0 records');
});
test('invalid CSV stays uncommitted and provides a downloadable error report',async ({page})=>{
  await page.locator('#import-control summary').click();
  await page.locator('#import-control input[type=file]').setInputFiles({name:'invalid.csv',mimeType:'text/csv',buffer:Buffer.from('Subject,Body\n,Missing subject\n')});
  await page.getByRole('button',{name:'Validate and preview'}).click();
  await expect(page.getByRole('heading',{name:'CSV validation failed'})).toBeVisible();
  await expect(page.locator('#import-errors')).toContainText('Subject is required');
  const promise=page.waitForEvent('download');await page.getByRole('button',{name:'Download error report'}).click();await promise;
  await page.getByRole('link',{name:'Return to grid'}).click();
  await expect(page.locator('#workspace-record-count')).toHaveText('0 records');
});
