/**
 * The licences of everything built into the app: the Go packages it links on
 * any of its systems, Go itself, and the npm packages the window uses.
 * NOTICE comes first, for what bava's own code was adapted from. The list
 * ships with the app and Help ▸ About shows it.
 *
 * Read from the packages as installed, so nothing here is kept by hand.
 */
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

/** The list's file, among the app's public files. */
export const LICENCES_FILE = 'LICENCES.txt';

export type Package = { name: string; version: string; licence: string; source: string; texts: string[] };

const REPO = resolve(fileURLToPath(new URL('../../', import.meta.url)));
const FRONTEND = join(REPO, 'frontend');

/** The systems bava is built for; each links packages of its own. */
const SYSTEMS = ['darwin', 'linux', 'windows'];

/** A package's licence, notice and patent files, a folder of them included. */
const LICENCE_FILE = /^(licen[cs]es?|copying|notice|patents|unlicense)\b/i;

/** What a package ships beside its code under such a name that is not a licence. */
const CODE_FILE = /\.(go|js|cjs|mjs|ts|json|map)$/i;

function licenceTexts(dir: string): string[] {
  const texts: string[] = [];
  for (const name of readdirSync(dir).sort()) {
    if (!LICENCE_FILE.test(name) || CODE_FILE.test(name)) continue;
    const path = join(dir, name);
    if (statSync(path).isDirectory()) {
      for (const inner of readdirSync(path).sort()) texts.push(readFileSync(join(path, inner), 'utf8'));
    } else {
      texts.push(readFileSync(path, 'utf8'));
    }
  }
  return texts.map((text) => text.replaceAll('\r\n', '\n').trim());
}

const go = (args: string[], env: Record<string, string> = {}) =>
  execFileSync('go', args, { cwd: REPO, encoding: 'utf8', env: { ...process.env, ...env }, maxBuffer: 64 * 1024 * 1024 });

/** The modules a release build links on `system`, as "path version folder". */
function goModules(system: string): string[] {
  const format = '{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}';
  // cgo on, as in the real builds: without it the packages behind it go unseen.
  return go(['list', '-deps', '-tags', 'production', '-f', format, '.'], { GOOS: system, CGO_ENABLED: '1' }).split('\n').filter(Boolean);
}

export function goPackages(): Package[] {
  const lines = new Set(SYSTEMS.flatMap(goModules));
  const packages = [...lines].map((line) => {
    const [name, version, dir] = line.split('\t') as [string, string, string];
    return { name, version, licence: '', source: `https://pkg.go.dev/${name}@${version}`, texts: licenceTexts(dir) };
  });
  // The version go.mod asks for, not this machine's: the list must read the same wherever it is written.
  const version = /^go (\S+)$/m.exec(readFileSync(join(REPO, 'go.mod'), 'utf8'))![1]!;
  packages.push({ name: 'Go', version, licence: '', source: 'https://go.dev', texts: licenceTexts(go(['env', 'GOROOT']).trim()) });
  return packages.sort((a, b) => (a.name.toLowerCase() < b.name.toLowerCase() ? -1 : 1));
}

type Manifest = {
  name: string;
  version: string;
  license?: string;
  author?: string | { name?: string };
  repository?: string | { url?: string };
  dependencies?: Record<string, string>;
  optionalDependencies?: Record<string, string>;
};

/** Built into the window although npm lists it as a tool: the components run on it. */
const BUILT_IN = ['svelte'];

/** Where a package `name` asked for from `from` lives, as Node looks for it. */
function packageDir(name: string, from: string): string | undefined {
  for (let dir = from; dir.startsWith(FRONTEND); dir = dirname(dir)) {
    const candidate = join(dir, 'node_modules', name);
    if (existsSync(join(candidate, 'package.json'))) return candidate;
  }
  return undefined;
}

const manifest = (dir: string) => JSON.parse(readFileSync(join(dir, 'package.json'), 'utf8')) as Manifest;

const MIT = (holder: string) => `MIT License

Copyright (c) ${holder}

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.`;

function npmPackage(dir: string): Package {
  const { name, version, license = '', author, repository } = manifest(dir);
  const url = typeof repository === 'string' ? repository : (repository?.url ?? '');
  const texts = licenceTexts(dir);
  // A few MIT packages leave the text out of what they publish.
  if (texts.length === 0 && license === 'MIT') texts.push(MIT((typeof author === 'string' ? author : author?.name) ?? `the ${name} authors`));
  return { name, version, licence: license, source: url.replace(/^git\+/, '').replace(/\.git$/, '') || `https://www.npmjs.com/package/${name}`, texts };
}

export function npmPackages(): Package[] {
  const root = manifest(FRONTEND);
  const found = new Map<string, Package>();
  const walk = (name: string, from: string) => {
    const dir = packageDir(name, from);
    // A package for another system, which npm leaves out here.
    if (!dir || found.has(dir)) return;
    found.set(dir, npmPackage(dir));
    const { dependencies = {}, optionalDependencies = {} } = manifest(dir);
    for (const next of Object.keys({ ...dependencies, ...optionalDependencies })) walk(next, dir);
  };
  for (const name of [...Object.keys(root.dependencies ?? {}), ...BUILT_IN]) walk(name, FRONTEND);
  const seen = new Set<string>();
  return [...found.values()]
    .filter(({ name, version }) => !seen.has(`${name}@${version}`) && seen.add(`${name}@${version}`))
    .sort((a, b) => (a.name + a.version < b.name + b.version ? -1 : 1));
}

const RULE = '-'.repeat(72);

/** One entry per package; packages that share a text to the letter share the entry. */
function entries(packages: Package[]): string {
  const byText = new Map<string, Package[]>();
  for (const p of packages) {
    const text = p.texts.join(`\n\n`);
    byText.set(text, [...(byText.get(text) ?? []), p]);
  }
  return [...byText].map(([text, sharing]) => {
    const heads = sharing.map((p) => `${p.name} ${p.version}${p.licence ? ` (${p.licence})` : ''}\n${p.source}`);
    return `${RULE}\n${heads.join('\n')}\n\n${text}\n`;
  }).join('\n');
}

export function licences(): string {
  const notice = readFileSync(join(REPO, 'NOTICE'), 'utf8').replaceAll('\r\n', '\n').trim();
  const fonts = readFileSync(join(FRONTEND, 'public/fonts/GEIST-OFL.txt'), 'utf8').replaceAll('\r\n', '\n').trim();
  return [
    notice,
    `${RULE}\nGeist and Geist Mono (the fonts)\n\n${fonts}`,
    `${'='.repeat(72)}\nGo packages in the app\n\n${entries(goPackages())}`,
    `${'='.repeat(72)}\nPackages in the app's window\n\n${entries(npmPackages())}`,
  ].join('\n\n').trimEnd() + '\n';
}
