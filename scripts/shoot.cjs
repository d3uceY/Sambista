const { chromium } = require('playwright');
const fs = require('fs');
const path = require('path');

const base = process.env.BASE || 'http://127.0.0.1:8099';
const out = path.join(process.cwd(), 'dev-docs', 'screenshots');
fs.mkdirSync(out, { recursive: true });

(async () => {
  const browser = await chromium.launch();
  const errors = [];

  async function makeContext(width, height, mobile) {
    const ctx = await browser.newContext({
      viewport: { width, height },
      deviceScaleFactor: 1,
      isMobile: mobile,
      hasTouch: mobile
    });
    const page = await ctx.newPage();
    page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
    page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()); });
    return { ctx, page };
  }

  async function login(page, shot) {
    await page.goto(base, { waitUntil: 'networkidle' });
    await page.waitForSelector('#login:not([hidden])');
    if (shot) await page.screenshot({ path: path.join(out, shot) });
    await page.fill('#password', 'demo');
    await page.click('#login-form button[type="submit"]');
    await page.waitForSelector('.overview-grid', { timeout: 10000 });
    await page.waitForTimeout(600);
  }

  const desktop = await makeContext(1440, 900, false);
  const page = desktop.page;
  await login(page, 'login.png');

  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  console.log('overview overflow px:', overflow);
  await page.screenshot({ path: path.join(out, 'overview.png') });

  await page.click('a[data-route="shares"]');
  await page.waitForSelector('.ledger');
  await page.waitForTimeout(300);
  await page.screenshot({ path: path.join(out, 'shares.png') });

  await page.click('button:has-text("New share")');
  await page.waitForSelector('dialog[open]');
  await page.waitForTimeout(250);
  await page.screenshot({ path: path.join(out, 'share-form.png') });
  await page.click('dialog button[aria-label="Close"]');

  await page.click('a[data-route="users"]');
  await page.waitForSelector('.ledger');
  await page.waitForTimeout(300);
  await page.screenshot({ path: path.join(out, 'users.png') });

  await page.click('a[data-route="activity"]');
  await page.waitForSelector('.ledger');
  await page.waitForTimeout(300);
  await page.screenshot({ path: path.join(out, 'activity.png') });

  await page.click('a[data-route="settings"]');
  await page.waitForSelector('.settings-grid');
  await page.waitForTimeout(300);
  await page.screenshot({ path: path.join(out, 'settings.png'), fullPage: true });

  const mobile = await makeContext(390, 844, true);
  const mp = mobile.page;
  await mp.goto(base, { waitUntil: 'networkidle' });
  await mp.waitForSelector('#login:not([hidden])');
  await mp.screenshot({ path: path.join(out, 'login-mobile.png') });
  await mp.fill('#password', 'demo');
  await mp.click('#login-form button[type="submit"]');
  await mp.waitForSelector('.overview-grid', { timeout: 10000 });
  await mp.waitForTimeout(500);
  const mov = await mp.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  console.log('mobile overflow px:', mov);
  await mp.screenshot({ path: path.join(out, 'overview-mobile.png') });
  await mp.click('#menu');
  await mp.waitForTimeout(250);
  await mp.screenshot({ path: path.join(out, 'nav-mobile.png') });
  await mp.click('a[data-route="shares"]');
  await mp.waitForTimeout(400);
  await mp.screenshot({ path: path.join(out, 'shares-mobile.png') });

  await browser.close();
  if (errors.length) {
    console.log('ERRORS:');
    errors.forEach((e) => console.log(e));
    process.exitCode = 1;
  } else {
    console.log('No browser errors.');
  }
})();
