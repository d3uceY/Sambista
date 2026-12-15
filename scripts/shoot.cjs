const { chromium } = require('playwright');
const fs = require('fs');
const path = require('path');

const base = process.env.BASE || 'http://127.0.0.1:8099';
const out = path.join(process.cwd(), 'dev-docs', 'screenshots', 'overview.png');
const monitorOut = path.join(process.cwd(), 'dev-docs', 'screenshots', 'monitor.png');
fs.mkdirSync(path.dirname(out), { recursive: true });

(async () => {
  const browser = await chromium.launch();
  const errors = [];
  const ctx = await browser.newContext({
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 1
  });
  const page = await ctx.newPage();
  page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
  page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()); });

  await page.goto(base, { waitUntil: 'networkidle' });
  await page.waitForSelector('#login:not([hidden])');
  const logo = await page.locator('#login .brand-mark').evaluate((img) => ({
    src: img.getAttribute('src'),
    loaded: img.complete && img.naturalWidth > 0
  }));
  if (!logo.loaded) errors.push('login logo did not load');

  await page.fill('#password', 'demo');
  await page.click('#login-form button[type="submit"]');
  await page.waitForSelector('.overview-grid', { timeout: 10000 });
  await page.waitForFunction(() => {
    const values = [...document.querySelectorAll('.host-load .load-value')];
    return values.length === 4 && values.every((v) => v.textContent.trim() !== '—');
  }, { timeout: 10000 });
  await page.waitForSelector('.overview-storage .donut', { timeout: 10000 });
  await page.waitForTimeout(400);

  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  console.log('overview overflow px:', overflow);
  console.log('login logo:', logo.src, logo.loaded ? 'loaded' : 'missing');
  await page.screenshot({ path: out });

  await page.click('a[data-route="monitor"]');
  await page.waitForSelector('.monitor-processes', { timeout: 10000 });
  await page.waitForSelector('.storage-fs .donut', { timeout: 10000 });
  await page.waitForTimeout(500);
  const monitorOverflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  console.log('monitor overflow px:', monitorOverflow);
  await page.screenshot({ path: monitorOut });

  await browser.close();
  if (errors.length) {
    console.log('ERRORS:');
    errors.forEach((e) => console.log(e));
    process.exitCode = 1;
  } else {
    console.log('No browser errors.');
  }
})();
