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
  await expect(page.getByRole('table')).toBeVisible();
  await expect(page.getByRole('columnheader',{name:'Subject'})).toBeVisible();
  await expect(page.getByRole('columnheader',{name:'Body'})).toBeVisible();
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
  await expect(page.locator('.operation-summary')).toContainText('Changed');
  await page.getByRole('button',{name:'Confirm update'}).click();
  await expect(page.getByRole('heading',{name:'Operation complete'})).toBeVisible();
  await page.goto('/admin/t/post?view=grid');
  await expect(page.locator('.sheet-table input[id$=-Subject][value=Changed]')).toHaveCount(1);
  await page.getByRole('checkbox',{name:'Select all records on page'}).check();
  await page.locator('#workspace-batch [name=action]').selectOption('delete');
  await page.getByRole('button',{name:'Review action'}).click();
  await expect(page.locator('.operation-notice-danger')).toContainText('permanently deleted');
  await expect(page.locator('.operation-summary')).not.toContainText('Field to update');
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

test('data management controls respond to selection, keyboard and narrow viewports', async ({page})=>{
  await importPosts(page,'Subject,Body\nOne,Example\nTwo,Example\nThree,Example\n');
  const batch=page.locator('#workspace-batch');
  await expect(batch.locator('[data-selection-count]')).toHaveText('0 selected');
  await expect(batch.locator('[data-active-selection]')).toBeHidden();
  await page.locator('[data-select-record]').first().check();
  await expect(batch.locator('[data-selection-count]')).toHaveText('1 selected');
  await expect(batch.locator('[data-active-selection]')).toBeVisible();
  await expect(page.locator('[data-select-page]')).toHaveJSProperty('indeterminate',true);
  await batch.locator('[data-clear-selection]').click();
  await expect(batch.locator('[data-active-selection]')).toBeHidden();
  await batch.locator('[name=bulk_scope]').selectOption('all');
  await expect(batch.locator('[data-selection-count]')).toHaveText('All 3 matching');
  await expect(batch.locator('[data-bulk-review]')).toBeEnabled();
  await expect(batch.getByRole('button',{name:'Export selected'})).toBeDisabled();
  await batch.locator('[name=action]').selectOption('delete');
  await expect(batch.locator('[data-bulk-update]').first()).toBeHidden();
  await batch.locator('[data-clear-selection]').click();
  await expect(batch.locator('[name=bulk_scope]')).toHaveValue('selected');

  const advanced=page.locator('#advanced-filter-control');
  await advanced.locator('summary').click();
  await advanced.getByRole('button',{name:'+ Add condition'}).click();
  await expect(advanced.locator('[data-condition] [name=adv_field]').last()).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(advanced).not.toHaveAttribute('open','');
  await expect(advanced.locator('summary')).toBeFocused();

  await page.setViewportSize({width:390,height:844});
  for(const id of ['advanced-filter-control','saved-views-control','export-control','import-control']){
    const details=page.locator('#'+id);
    await details.locator('summary').click();
    const panel=details.locator('.workspace-data-panel');
    await expect(panel).toBeVisible();
    const box=await panel.boundingBox();
    expect(box.x).toBeGreaterThanOrEqual(0);
    expect(box.x+box.width).toBeLessThanOrEqual(391);
    await details.locator('summary').click();
  }
  const importControl=page.locator('#import-control');
  await importControl.locator('summary').click();
  await importControl.locator('input[type=file]').setInputFiles({name:'mobile.csv',mimeType:'text/csv',buffer:Buffer.from('Subject,Body\nMobile,Record\n')});
  await importControl.getByRole('button',{name:'Validate and preview'}).click();
  await expect(page.getByRole('heading',{name:'Review import'})).toBeVisible();
  await expect(page.getByRole('table')).toBeVisible();
  const card=await page.locator('.operation-card').boundingBox();
  expect(card.x+card.width).toBeLessThanOrEqual(391);
  await page.getByRole('link',{name:'Cancel'}).click();
  await expect(page.locator('#workspace-record-count')).toHaveText('3 records');
});
