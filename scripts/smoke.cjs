const { chromium } = require('playwright');

const base = process.env.BASE || 'http://127.0.0.1:8099';

(async () => {
  const browser = await chromium.launch();
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const page = await ctx.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
  page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()); });

  await page.goto(base, { waitUntil: 'networkidle' });
  await page.fill('#password', 'demo');
  await page.click('#login-form button[type="submit"]');
  await page.waitForSelector('.overview-grid');
  await page.waitForFunction(() => {
    const values = [...document.querySelectorAll('.host-load .load-value')];
    return values.length === 4 && values.every((v) => v.textContent.trim() !== '—');
  }, { timeout: 10000 });
  const hostLoad = await page.locator('.host-load').innerText();
  if (!/2 cores.*4 threads/.test(hostLoad)) throw new Error('overview host load CPU topology missing');
  console.log('overview host load ok');

  // Resource monitor and its distro mark.
  await page.click('a[data-route="monitor"]');
  await page.waitForSelector('.monitor-processes', { timeout: 10000 });
  if ((await page.locator('.monitor-stat').count()) !== 4) throw new Error('monitor cards missing');
  const monitorCpu = await page.locator('.monitor-stat').first().locator('.stat-note').innerText();
  if (!/threads/.test(monitorCpu)) throw new Error('monitor CPU topology missing threads');
  if (!(await page.locator('.monitor-temps .temp-item').count())) throw new Error('monitor temperatures missing');
  const monitorLogo = await page.locator('.monitor-meta .distro-mark').evaluate((img) => ({
    src: img.getAttribute('src'),
    loaded: img.complete && img.naturalWidth > 0
  }));
  if (!monitorLogo.loaded) throw new Error('monitor distro mark did not load');
  console.log('monitor ok');

  // Create a share from the Shares page.
  await page.click('a[data-route="shares"]');
  await page.waitForSelector('.ledger');
  await page.click('button:has-text("New share")');
  await page.fill('input[name="name"]', 'Smoke');
  await page.fill('input[name="path"]', '/srv/smoke');
  await page.fill('input[name="comment"]', 'Smoke test');
  await page.evaluate(() => document.querySelector('.info-btn[aria-label="About Create mask"]').click());
  await page.waitForSelector('.info-menu:popover-open');
  if (!/Applies to files created through this share/.test(await page.locator('.info-menu:popover-open').innerText())) throw new Error('mask help missing');
  await page.keyboard.press('Escape');
  await page.waitForFunction(() => !document.querySelector('.info-menu').matches(':popover-open'));
  if (!(await page.locator('dialog[open]').count())) throw new Error('help closed the share dialog');
  await page.fill('input[name="owner"]', 'smoke');
  await page.fill('input[name="group"]', 'staff');
  await page.evaluate(() => document.querySelector('#share-allowed').click());
  await page.waitForSelector('#share-allowed-menu:popover-open .access-option');
  await page.locator('#share-allowed-menu .access-option').filter({ has: page.getByText('deuce', { exact: true }) }).locator('input').check();
  if (!(await page.locator('#share-allowed .access-chip-text').allInnerTexts()).includes('deuce')) throw new Error('allowed user chip missing');
  await page.keyboard.press('Escape');
  await page.evaluate(() => document.querySelector('#share-write').click());
  await page.waitForSelector('#share-write-menu:popover-open .access-option');
  await page.locator('#share-write-menu .access-option').filter({ hasText: '@staff' }).locator('input').check();
  if (!(await page.locator('#share-write .access-chip-text').allInnerTexts()).includes('@staff')) throw new Error('write-list chip missing');
  await page.keyboard.press('Escape');
  await page.evaluate(() => document.querySelector('#share-folder-mode-permissions').click());
  await page.waitForSelector('#share-folder-mode-menu:popover-open');
  await page.locator('#share-folder-mode-menu input[aria-label="Other read"]').uncheck();
  await page.locator('#share-folder-mode-menu input[aria-label="Other execute"]').uncheck();
  await page.keyboard.press('Escape');
  if ((await page.inputValue('input[name="dir_mode"]')) !== '0750') throw new Error('permission picker did not update folder mode');
  await page.check('input[name="create_dir"]');
  await page.click('dialog button[type="submit"]');
  await page.waitForSelector('td:has-text("Smoke")', { timeout: 10000 });
  await page.waitForSelector('td:has-text("smoke:staff 0750")', { timeout: 10000 });
  console.log('share created with folder permissions');

  // Edit it.
  await page.click('button[aria-label="Edit Smoke"]');
  await page.fill('input[name="comment"]', 'Edited smoke');
  await page.click('dialog button[type="submit"]');
  await page.waitForSelector('text=Edited smoke', { timeout: 10000 });
  console.log('share edited');

  // Delete it.
  await page.click('button[aria-label="Delete Smoke"]');
  await page.waitForSelector('dialog[open]');
  await page.click('dialog button[type="submit"]');
  await page.waitForTimeout(800);
  if (await page.locator('td:has-text("Smoke")').count()) throw new Error('share still present');
  console.log('share deleted');

  // Add a user.
  await page.click('a[data-route="users"]');
  await page.waitForSelector('.ledger');
  await page.click('button:has-text("Add user")');
  await page.fill('input[name="name"]', 'smoke');
  await page.fill('dialog input[name="password"]', 'password123');
  await page.fill('dialog input[name="confirm"]', 'password123');
  await page.click('dialog button[type="submit"]');
  await page.waitForSelector('td:has-text("smoke")', { timeout: 10000 });
  console.log('user added');

  // Change password.
  await page.click('button[aria-label="Change password for smoke"]');
  await page.fill('dialog input[name="password"]', 'password456');
  await page.fill('dialog input[name="confirm"]', 'password456');
  await page.click('dialog button[type="submit"]');
  await page.waitForTimeout(800);
  console.log('password changed');

  // Disable and enable.
  await page.click('button[aria-label="Disable smoke"]');
  await page.waitForTimeout(800);
  await page.click('button[aria-label="Enable smoke"]');
  await page.waitForTimeout(800);
  console.log('user toggled');

  // Remove.
  await page.click('button[aria-label="Remove smoke"]');
  await page.waitForSelector('dialog[open]');
  await page.click('dialog button[type="submit"]');
  await page.waitForTimeout(800);
  if (await page.locator('td:has-text("smoke")').count()) throw new Error('user still present');
  console.log('user removed');

  // Config test dialog.
  await page.click('a[data-route="settings"]');
  await page.waitForSelector('.settings-grid');
  await page.click('button:has-text("Test config")');
  await page.waitForSelector('dialog[open]');
  await page.waitForSelector('text=Config valid');
  await page.click('dialog button:has-text("Close")');
  console.log('config test ok');

  // Restore the first backup.
  await page.click('button.btn-sm:has-text("Restore")');
  await page.waitForSelector('dialog[open]');
  await page.click('dialog button[type="submit"]');
  await page.waitForSelector('text=Config restored', { timeout: 10000 });
  console.log('restore ok');

  // Boot toggle.
  await page.click('button:has-text("Disable at boot")');
  await page.waitForSelector('text=Samba disabled at boot', { timeout: 10000 });
  await page.click('button:has-text("Enable at boot")');
  await page.waitForSelector('text=Samba enabled at boot', { timeout: 10000 });
  console.log('boot toggle ok');

  // Reload service.
  await page.click('button:has-text("Reload config")');
  await page.waitForSelector('text=Config reloaded', { timeout: 10000 });
  console.log('reload ok');

  await browser.close();
  if (errors.length) {
    console.log('ERRORS:');
    errors.forEach((e) => console.log(e));
    process.exitCode = 1;
  } else {
    console.log('smoke ok');
  }
})().catch((e) => { console.error(e); process.exit(1); });
