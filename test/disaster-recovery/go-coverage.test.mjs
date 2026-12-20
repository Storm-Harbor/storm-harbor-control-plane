import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const check = fileURLToPath(new URL('../../scripts/check-go-coverage.sh', import.meta.url));

test('Go coverage stays isolated to one protected push attempt', () => {
  const workflow = readFileSync(new URL('../../.github/workflows/go-cli.yml', import.meta.url), 'utf8');
  assert.equal(workflow.match(/-coverprofile=/g)?.length, 1);
  const marker = '      - name: Retain the protected push coverage profile';
  const [before, step] = workflow.split(marker);
  assert.match(before, /go test -race.*-coverprofile=\.artifacts\/coverage\.out[\s\S]+bash scripts\/check-go-coverage\.sh/);
  const guard = step.split('uses:')[0].trim().replace(/\s+/gu, ' ');
  assert.equal(guard, "if: >- runner.os == 'Linux' && github.event_name == 'push' && github.ref_protected && github.repository == 'Storm-Harbor/storm-harbor-control-plane' && (github.ref == 'refs/heads/develop' || github.ref == 'refs/heads/master')");
  assert.match(step, /uses: actions\/upload-artifact@[a-f0-9]{40}/);
  assert.deepEqual(step.split('with:')[1].split('\n\n')[0].trim().split('\n').map(line => line.trim()), [
    'name: go-coverage-${{ github.run_id }}-${{ github.run_attempt }}',
    'path: .artifacts/coverage.out',
    'include-hidden-files: true',
    'if-no-files-found: error',
    'retention-days: 3',
  ]);
});

test('coverage guard accepts repeated blocks and denies malformed, foreign, partial or linked profiles', (t) => {
  const cwd = mkdtempSync(join(tmpdir(), 'storm-coverage-'));
  t.after(() => rmSync(cwd, { force: true, recursive: true }));
  const files = ['cmd/demo/main.go', 'internal/demo/parse.go'];
  for (const dir of ['cmd/demo', 'internal/demo', '.artifacts']) mkdirSync(join(cwd, dir), {recursive: true});
  for (const name of [...files, 'internal/demo/parse_test.go']) writeFileSync(join(cwd, name), 'package demo\n');
  execFileSync('git', ['init', '--quiet'], { cwd });
  execFileSync('git', ['add', '--', 'cmd', 'internal'], { cwd });
  const report = join(cwd, '.artifacts/coverage.out');
  const run = () => spawnSync('bash', [check], { cwd, encoding: 'utf8' });
  assert.notEqual(run().status, 0);
  const [a,b] = files.map(file => 'github.com/Storm-Harbor/storm-harbor-control-plane/' + file + ':1.1,2.2 1 1\n');
  const good = 'mode: atomic\n' + a + b + a;
  writeFileSync(report, good);
  assert.equal(run().status, 0);
  for (const data of ['', 'mode: atomic\n', good.replace('atomic','set'), 'mode: atomic\n'+a,
    good.replace('cmd/demo','cmd/..'), good.replace('cmd/demo','/outside'),
    good.replace('1.1,2.2','1.1,2.2 extra'), good+b.replace('parse.go','foreign.go'),
    good+'private-canary\n', good+'x'.repeat(1048576)]) {
    writeFileSync(report, data);
    const result = run();
    assert.notEqual(result.status, 0);
    assert.doesNotMatch(result.stdout + result.stderr, /private-canary/);
  }
  rmSync(report);
  writeFileSync(join(cwd, 'outside'), good);
  symlinkSync('../outside', report);
  assert.notEqual(run().status, 0);
});
