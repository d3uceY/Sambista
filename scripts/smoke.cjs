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

  // Create a share from the Shares page.
  await page.click('a[data-route="shares"]');
  await page.waitForSelector('.ledger');
  await page.click('button:has-text("New share")');
  await page.fill('input[name="name"]', 'Smoke');
  await page.fill('input[name="path"]', '/srv/smoke');
  await page.fill('input[name="comment"]', 'Smoke test');
  await page.fill('input[name="owner"]', 'smoke');
  await page.fill('input[name="group"]', 'staff');
  await page.fill('input[name="dir_mode"]', '0750');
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
