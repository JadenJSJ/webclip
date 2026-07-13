#!/usr/bin/env node

import { existsSync, mkdtempSync, readFileSync, rmSync, statSync } from 'node:fs';
import { homedir, tmpdir } from 'node:os';
import { basename, dirname, join, parse, resolve } from 'node:path';
import { spawnSync } from 'node:child_process';
import { createInterface } from 'node:readline/promises';
import process from 'node:process';

const parsed = parseArguments(process.argv.slice(2));
const baseURL = await resolveBaseURL(parsed.options.baseUrl);
await validateInstance(baseURL);

try {
  switch (parsed.command) {
    case 'create':
      requirePositionals(parsed, 1);
      await upload('create', parsed.positionals[0]);
      break;
    case 'revise':
      requirePositionals(parsed, 2);
      await upload('revise', parsed.positionals[1], parsed.positionals[0]);
      break;
    case 'history':
      requirePositionals(parsed, 1);
      await history(parsed.positionals[0]);
      break;
    case 'restore':
      requirePositionals(parsed, 2);
      await restore(parsed.positionals[0], parsed.positionals[1]);
      break;
    default:
      usage(`Unknown or missing command: ${parsed.command || '(none)'}`);
  }
} catch (error) {
  fail(error instanceof Error ? error.message : String(error));
}

async function upload(mode, input, artifactID = '') {
  const prepared = prepareInput(input);
  try {
    const endpoint = mode === 'create' ? 'api/artifacts' : `api/artifacts/${encodeURIComponent(artifactID)}/revisions`;
    const args = ['--fail-with-body', '--silent', '--show-error', '-X', 'POST', '-F', `file=@${prepared.path}`];
    if (mode === 'create') {
      if (parsed.options.title) args.push('-F', `title=${parsed.options.title}`);
      if (parsed.options.description) args.push('-F', `description=${parsed.options.description}`);
      if (parsed.options.expiresAt !== undefined) args.push('-F', `expiresAt=${parsed.options.expiresAt}`);
    }
    args.push(new URL(endpoint, baseURL).toString());
    const result = run('curl', args);
    const body = parseJSON(result.stdout, 'WebClip returned an invalid response');
    if (parsed.options.json) {
      console.log(JSON.stringify(body, null, 2));
      return;
    }
    const viewer = mode === 'create' ? body?.links?.viewer : body?.artifact?.links?.viewer;
    if (!viewer) throw new Error('WebClip response did not include a viewer URL');
    console.log(new URL(viewer, baseURL).toString());
  } finally {
    prepared.cleanup?.();
  }
}

async function history(artifactID) {
  const body = await api(`api/artifacts/${encodeURIComponent(artifactID)}/revisions`);
  if (parsed.options.json) {
    console.log(JSON.stringify(body, null, 2));
    return;
  }
  for (const revision of body.items || []) {
    console.log(`${revision.revision}\t${revision.createdAt}\t${revision.sourceName}\t${new URL(revision.links.viewer, baseURL)}`);
  }
}

async function restore(artifactID, rawRevision) {
  const revision = Number(rawRevision);
  if (!Number.isSafeInteger(revision) || revision < 0) throw new Error('Revision must be a zero-based integer');
  const body = await api(`api/artifacts/${encodeURIComponent(artifactID)}/revisions/${revision}/restore`, { method: 'POST' });
  if (parsed.options.json) {
    console.log(JSON.stringify(body, null, 2));
    return;
  }
  const viewer = body?.artifact?.links?.viewer;
  if (!viewer) throw new Error('WebClip response did not include a viewer URL');
  console.log(new URL(viewer, baseURL).toString());
}

function prepareInput(input) {
  const absolute = resolve(input);
  if (!existsSync(absolute)) throw new Error(`Input does not exist: ${input}`);
  if (!statSync(absolute).isDirectory()) return { path: absolute };
  const temporary = mkdtempSync(join(tmpdir(), 'webclip-artifact-'));
  const archive = join(temporary, `${basename(absolute) || 'artifact'}.zip`);
  const zip = spawnSync('zip', ['-qr', archive, '.', '-x', '.git/*', '*/.git/*'], { cwd: absolute, encoding: 'utf8' });
  if (zip.error?.code === 'ENOENT') {
    const python = findPython();
    const source = `import os,sys,zipfile\nroot,out=sys.argv[1:3]\nwith zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED) as z:\n for base,dirs,files in os.walk(root):\n  dirs[:]=[d for d in dirs if d!='.git']\n  for name in files:\n   p=os.path.join(base,name); z.write(p,os.path.relpath(p,root))`;
    run(python, ['-c', source, absolute, archive]);
  } else if (zip.status !== 0) {
    throw new Error(zip.stderr.trim() || 'Unable to package directory');
  }
  return { path: archive, cleanup: () => rmSync(temporary, { recursive: true, force: true }) };
}

async function resolveBaseURL(explicit) {
  if (explicit !== undefined) return normalizeBaseURL(explicit, '--base-url');
  if (process.env.WEBCLIP_BASE_URL) return normalizeBaseURL(process.env.WEBCLIP_BASE_URL, 'WEBCLIP_BASE_URL');
  let directory = resolve(process.cwd());
  while (true) {
    const candidate = join(directory, 'webclip.json');
    const configured = readConfiguredBaseURL(candidate);
    if (configured) return configured;
    const parent = dirname(directory);
    if (parent === directory) break;
    directory = parent;
  }
  const globalConfig = readConfiguredBaseURL(join(homedir(), '.config', 'webclip', 'config.json'));
  if (globalConfig) return globalConfig;
  if (process.stdin.isTTY && process.stdout.isTTY) {
    const prompt = createInterface({ input: process.stdin, output: process.stdout });
    const answer = await prompt.question('WebClip base URL: ');
    prompt.close();
    return normalizeBaseURL(answer, 'interactive response');
  }
  throw new Error('No WebClip base URL configured. Ask the user, pass --base-url, set WEBCLIP_BASE_URL, or create webclip.json.');
}

function readConfiguredBaseURL(file) {
  if (!existsSync(file)) return '';
  let data;
  try {
    data = JSON.parse(readFileSync(file, 'utf8'));
  } catch (error) {
    throw new Error(`Invalid JSON in ${file}: ${error.message}`);
  }
  if (data?.baseUrl === undefined || data.baseUrl === '') return '';
  return normalizeBaseURL(data.baseUrl, file);
}

function normalizeBaseURL(value, source) {
  if (typeof value !== 'string') throw new Error(`baseUrl in ${source} must be a string`);
  let url;
  try {
    url = new URL(value.trim());
  } catch {
    throw new Error(`Invalid WebClip base URL from ${source}`);
  }
  if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password || url.search || url.hash) {
    throw new Error(`WebClip base URL from ${source} must be an HTTP(S) URL without credentials, query, or fragment`);
  }
  url.pathname = `${url.pathname.replace(/\/+$/, '')}/`;
  return url;
}

async function validateInstance(url) {
  const response = await fetch(new URL('api/config', url), { signal: AbortSignal.timeout(10_000) }).catch((error) => {
    throw new Error(`Cannot reach WebClip at ${url}: ${error.message}`);
  });
  if (!response.ok) throw new Error(`WebClip configuration check failed with HTTP ${response.status}`);
  const config = await response.json().catch(() => null);
  if (config?.name !== 'webclip') throw new Error(`${url} does not appear to be a WebClip instance`);
}

async function api(path, init) {
  const response = await fetch(new URL(path, baseURL), init);
  const text = await response.text();
  const body = text ? parseJSON(text, 'WebClip returned an invalid response') : null;
  if (!response.ok) throw new Error(body?.error || `WebClip request failed with HTTP ${response.status}`);
  return body;
}

function parseArguments(argv) {
  const command = argv.shift() || '';
  const positionals = [];
  const options = {};
  const names = { '--base-url': 'baseUrl', '--title': 'title', '--description': 'description', '--expires-at': 'expiresAt' };
  while (argv.length) {
    const value = argv.shift();
    if (value === '--json') {
      options.json = true;
    } else if (names[value]) {
      if (!argv.length) usage(`${value} requires a value`);
      options[names[value]] = argv.shift();
    } else if (value.startsWith('--')) {
      usage(`Unknown option: ${value}`);
    } else {
      positionals.push(value);
    }
  }
  return { command, positionals, options };
}

function requirePositionals(value, count) {
  if (value.positionals.length !== count) usage(`${value.command} expects ${count} argument${count === 1 ? '' : 's'}`);
}

function findPython() {
  for (const command of ['python3', 'python']) {
    const result = spawnSync(command, ['--version'], { encoding: 'utf8' });
    if (!result.error && result.status === 0) return command;
  }
  throw new Error('Directory uploads require either zip or Python 3');
}

function run(command, args) {
  const result = spawnSync(command, args, { encoding: 'utf8', maxBuffer: 16 << 20 });
  if (result.error?.code === 'ENOENT') throw new Error(`${command} is required but was not found`);
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error(result.stderr.trim() || result.stdout.trim() || `${command} failed`);
  return result;
}

function parseJSON(value, message) {
  try {
    return JSON.parse(value);
  } catch {
    throw new Error(message);
  }
}

function usage(message) {
  if (message) console.error(`Error: ${message}\n`);
  console.error('Usage: webclip-upload.mjs <create|revise|history|restore> ... [--base-url URL] [--json]');
  process.exit(2);
}

function fail(message) {
  console.error(`Error: ${message}`);
  process.exit(1);
}
