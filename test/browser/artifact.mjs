import {expect} from '@playwright/test';
import {resolve,sep} from 'node:path';
import {access} from 'node:fs/promises';

// Serve the real build at its canonical origin so Material instant navigation is exercised.
export async function serveArtifact({context,baseURL}) {
  await context.route(`${baseURL}**`,async route=>{
    const url=new URL(route.request().url());
    const path=url.pathname.slice(new URL(baseURL).pathname.length);
    const root=resolve('site');
    const file=resolve(root,decodeURIComponent(path+(path.endsWith('/')||!path?'index.html':'')));
    expect(file.startsWith(root+sep)).toBe(true);
    try {await access(file);} catch {await route.fulfill({status:404,body:'Not found'});return;}
    await route.fulfill({path:file});
  });
}
