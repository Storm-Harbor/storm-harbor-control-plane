import {build} from 'esbuild';
import {mkdir,readFile,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import './check-runtime.mjs';

const root=resolve(import.meta.dirname,'..');
const out=resolve(root,'docs/assets/generated');
await mkdir(out,{recursive:true});
await build({entryPoints:[resolve(root,'docs/javascripts/joint-diagrams.js')],outfile:resolve(out,'diagrams.js'),bundle:true,minify:true,format:'iife',platform:'browser',target:['es2022'],legalComments:'linked'});
let notices='Storm Harbor documentation diagram dependencies\n\n';
for(const name of ['@joint/core','@dagrejs/dagre','@dagrejs/graphlib']) {
  const entry=resolve(root,'node_modules',name,'package.json');
  const meta=JSON.parse(await readFile(entry,'utf8'));
  notices+=`${name} ${meta.version} (${meta.license})\nhttps://www.npmjs.com/package/${name}/v/${meta.version}\n\n`;
  notices+=await readFile(resolve(entry,'..','LICENSE'),'utf8');
  notices+='\n\n';
}
await writeFile(resolve(out,'third-party-notices.txt'),notices);
console.log('Bundled pinned Community diagram assets locally; no visitor-side diagram CDN is required.');
