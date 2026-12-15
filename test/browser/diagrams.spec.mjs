import {expect,test} from '@playwright/test';
import {serveArtifact} from './artifact.mjs';
import {readFile} from 'node:fs/promises';

test.beforeEach(serveArtifact);
const pages=[['',1],['product/overview/',1],['architecture/control-plane/',3],['architecture/inventory/',1],['architecture/security/',1],['architecture/federated-source-of-truth/',1],['operations/pipelines/',2],['operations/evidence/',1],['kubernetes/crds-and-operator/',3],['SPECS-HARBOR-LENS/',1],['getting-started/recovery-dashboard/',1]];
for(const [path,count] of pages) {
  test(`readable local Community diagrams at ${path||'home'}`,async({page,context})=>{
    const errors=[];const remote=[];
    page.on('pageerror',error=>errors.push(error.message));
    page.on('request',request=>{if(/cdn.jsdelivr.net.*joint|unpkg.com.*joint/.test(request.url()))remote.push(request.url());});
    await context.route('https://cdn.jsdelivr.net/**',route=>route.abort());
    await page.setViewportSize({width:1440,height:1000});
    await page.goto(path);
    const figures=page.locator('.joint-diagram');
    await expect(figures).toHaveCount(count);
    for(const figure of await figures.all()) {
      await expect(figure).toHaveAttribute('data-ready','true');
      await expect(figure).toHaveAttribute('data-zoom','1');
      await expect(figure.locator('.joint-card-label').first()).toHaveCSS('font-size','14px');
      expect(await figure.locator('svg .joint-element').count()).toBeGreaterThan(0);
      await figure.getByText('Text alternative and diagram source',{exact:true}).click();
      await expect(figure.locator('pre.joint-diagram-source')).toBeVisible();
      await expect(figure.locator('tbody tr')).toHaveCount(Number(await figure.getAttribute('data-edges')));
    }
    expect(errors).toEqual([]);expect(remote).toEqual([]);
    expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
  });
}

test('inspect dependencies, zoom, fit and expanded view preserve meaning and keyboard focus',async({page},testInfo)=>{
  await page.setViewportSize({width:1440,height:1000});
  await page.goto('architecture/inventory/');
  const figure=page.locator('.joint-diagram');
  await expect(figure).toHaveAttribute('data-ready','true');
  const select=figure.getByRole('combobox',{name:'Inspect a component'});
  await select.selectOption('D');
  await expect(figure.locator('.joint-diagram__selection')).toContainText('Cloud SQL');
  await expect(figure.locator('.joint-diagram__selection')).toContainText('Recovery points');
  await select.selectOption('S');
  await figure.locator('[model-id="D"]').click();
  await expect(figure.locator('.joint-diagram__selection')).toContainText('Cloud SQL');
  await figure.getByRole('button',{name:'Zoom in',exact:true}).click();
  await expect.poll(async()=>Number(await figure.getAttribute('data-zoom'))).toBeGreaterThan(1);
  await figure.getByRole('button',{name:'Fit whole diagram'}).click();
  await expect.poll(async()=>Number(await figure.getAttribute('data-zoom'))).toBeLessThan(1);
  await figure.getByRole('button',{name:'Reset to readable size'}).click();
  await expect(figure).toHaveAttribute('data-zoom','1');
  const expand=figure.getByRole('button',{name:'Expand diagram',exact:true});
  await expand.focus();await page.keyboard.press('Enter');
  const dialog=page.getByRole('dialog',{name:/expanded diagram/});
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole('button',{name:'Expand diagram',exact:true})).toBeDisabled();
  await expect(dialog.getByRole('button',{name:'Close expanded view'})).toBeFocused();
  await expect(dialog.locator('.joint-diagram__selection')).toContainText('Cloud SQL');
  await page.keyboard.press('Escape');
  await expect(dialog).toHaveCount(0);await expect(expand).toBeEnabled();await expect(expand).toBeFocused();
  await figure.screenshot({path:testInfo.outputPath('docs-inventory-desktop.png'),style:'.md-header,.md-banner {visibility:hidden!important}'});
});

test('mobile diagrams retain readable text, ordered sequence messages and navigation',async({page},testInfo)=>{
  await page.setViewportSize({width:390,height:844});
  await page.goto('architecture/federated-source-of-truth/');
  const figure=page.locator('.joint-diagram');
  await expect(figure).toHaveAttribute('data-ready','true');
  await expect(figure.locator('.joint-card-label').first()).toHaveCSS('font-size','14px');
  await expect(figure.locator('.joint-card-label').first()).toContainText('Authoritative source');
  await expect(figure.locator('.joint-card-label').first()).toContainText('snapshot or delta + cursor');
  await figure.getByRole('combobox').selectOption('P');
  await expect(figure.locator('.joint-diagram__selection')).toContainText('evaluate freshness, drift, RTO and RPO');
  expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
  await figure.screenshot({path:testInfo.outputPath('docs-sequence-mobile.png'),style:'.md-header,.md-banner {visibility:hidden!important}'});
});

test('state transitions, self messages and evidence branches keep their direction in text alternatives',async({page})=>{
  await page.goto('architecture/control-plane/');
  const state=page.locator('.joint-diagram').nth(2);
  await state.getByText('Text alternative and diagram source',{exact:true}).click();
  await expect(state.getByRole('row').filter({hasText:'explicit resume'})).toHaveText(/Paused.*Running.*explicit resume/);
  await expect(state.getByRole('row').filter({hasText:'policy fails'})).toHaveText(/Planning.*Rejected.*policy fails/);
  await page.goto('architecture/federated-source-of-truth/');
  const sequence=page.locator('.joint-diagram');
  await sequence.getByText('Text alternative and diagram source',{exact:true}).click();
  await expect(sequence.getByRole('row').filter({hasText:'upsert by canonical identity'})).toHaveText(/Inventory.*Inventory.*upsert by canonical identity/);
  await page.goto('kubernetes/crds-and-operator/');
  const replies=page.locator('.joint-diagram').nth(2);
  await replies.getByText('Text alternative and diagram source',{exact:true}).click();
  await expect(replies.getByRole('row').filter({hasText:'cluster endpoint and verified UID'})).toHaveText(/GCP adapter.*External control plane.*cluster endpoint and verified UID/);
});

test('instant navigation installs exactly one diagram workspace per source',async({page})=>{
  await page.setViewportSize({width:1440,height:1000});
  await page.goto('');await expect(page.locator('.joint-diagram')).toHaveCount(1);
  await page.evaluate(()=>{window.diagramNavigation='same-document';});
  await page.getByRole('link',{name:'Read the diagram guide',exact:true}).click();
  await expect(page).toHaveURL(/\/product\/diagrams\/$/);
  expect(await page.evaluate(()=>window.diagramNavigation)).toBe('same-document');
  await page.getByRole('link',{name:'Inventory and dependencies',exact:true}).filter({visible:true}).last().click();
  await expect(page.locator('.joint-diagram')).toHaveCount(1);
  await expect(page.locator('.joint-diagram')).toHaveAttribute('data-ready','true');
  await page.goBack();await expect(page.locator('.joint-diagram')).toHaveCount(0);
  await page.goForward();await expect(page.locator('.joint-diagram')).toHaveCount(1);
  await expect(page.getByRole('button',{name:'Expand diagram'})).toHaveCount(1);
});

test('both color schemes keep the same diagram labels and readable controls',async({page})=>{
  const fills=[];
  for(const scheme of ['light','dark']) {
    await page.emulateMedia({colorScheme:scheme});await page.goto('architecture/inventory/');
    if(await page.locator('body').getAttribute('data-md-color-scheme')!==`storm-harbor-${scheme}`) {
      await page.getByTitle(scheme==='dark'?'Use dark theme':'Use light theme',{exact:true}).click();
    }
    await expect(page.locator('body')).toHaveAttribute('data-md-color-scheme',`storm-harbor-${scheme}`);
    await expect(page.locator('.joint-diagram')).toHaveAttribute('data-ready','true');
    await expect(page.locator('.joint-card-label').first()).toContainText('checkout-service');
    fills.push(await page.locator('.joint-card-label').first().evaluate(el=>getComputedStyle(el).fill));
    const contrast=await page.locator('.md-banner').evaluate(banner=>{
      const luminance=color=>{
        const rgb=color.match(/[\d.]+/g).slice(0,3).map(Number).map(value=>{
          value/=255;return value<=.04045?value/12.92:((value+.055)/1.055)**2.4;
        });
        return rgb[0]*.2126+rgb[1]*.7152+rgb[2]*.0722;
      };
      const foreground=luminance(getComputedStyle(banner.querySelector('.md-banner__inner')).color);
      const background=luminance(getComputedStyle(banner).backgroundColor);
      return (Math.max(foreground,background)+.05)/(Math.min(foreground,background)+.05);
    });
    expect(contrast).toBeGreaterThanOrEqual(4.5);
  }
  expect(fills[0]).not.toBe(fills[1]);
});

test('source remains readable without JavaScript or the optional diagram bundle',async({browser,baseURL})=>{
  for(const javaScriptEnabled of [false,true]) {
    const context=await browser.newContext({javaScriptEnabled});
    try {
      await serveArtifact({context,baseURL});
      if(javaScriptEnabled)await context.route('**/assets/generated/diagrams.js',route=>route.abort());
      const page=await context.newPage();await page.goto(new URL('architecture/inventory/',baseURL).href);
      await expect(page.locator('pre.joint-diagram-source')).toBeVisible();
      await expect(page.locator('pre.joint-diagram-source')).toContainText('Cloud SQL');
      await expect(page.locator('.joint-diagram')).toHaveCount(0);
    } finally {await context.close();}
  }
});

test('diagram labels stay text when source includes HTML-like content',async({page,context,baseURL})=>{
  const html=(await readFile('site/architecture/inventory/index.html','utf8')).replace('checkout-service','&lt;img src=x onerror=window.diagramXss=true&gt;');
  await context.route(new URL('architecture/inventory/',baseURL).href,route=>route.fulfill({contentType:'text/html',body:html}));
  await page.goto('architecture/inventory/');
  await expect(page.locator('.joint-diagram')).toHaveAttribute('data-ready','true');
  await expect(page.locator('.joint-card-label').first()).toContainText('<img');
  expect(await page.evaluate(()=>window.diagramXss)).toBeUndefined();
  await expect(page.locator('.joint-diagram img')).toHaveCount(0);
});
