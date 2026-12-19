#!/usr/bin/env node

// Generate the Go catalog from the public CommandCode Provider API feed:
//   tmp=$(mktemp) && node scripts/gen-commandcode-goat-catalog.mjs > "$tmp" && gofmt -w "$tmp" && mv "$tmp" internal/providers/commandcode_goat_catalog.go
// Use --input <path> for a saved JSON payload or --url <URL> for a different
// feed endpoint. Requests send an explicit 9RouterX User-Agent. The temporary
// file keeps a failed fetch from truncating the checked-in catalog.

import { readFile } from 'node:fs/promises';
import process from 'node:process';

const DEFAULT_URL = 'https://api.commandcode.ai/provider/v1/models';
const USER_AGENT = '9RouterX-catalog-snapshot/1.0';
function usage() {
  console.error('Usage: node scripts/gen-commandcode-goat-catalog.mjs [--input path | --url URL]');
  process.exit(2);
}

function parseArgs(args) {
  let inputPath = '';
  let url = DEFAULT_URL;
  for (let i = 0; i < args.length; i += 1) {
    if (args[i] === '--input' && args[i + 1]) inputPath = args[++i];
    else if (args[i] === '--url' && args[i + 1]) url = args[++i];
    else usage();
  }
  return { inputPath, url };
}

async function loadPayload({ inputPath, url }) {
  if (inputPath) return JSON.parse(await readFile(inputPath, 'utf8'));
  const response = await fetch(url, { headers: { Accept: 'application/json', 'User-Agent': USER_AGENT } });
  if (!response.ok) throw new Error('catalog request failed: HTTP ' + response.status);
  return response.json();
}

function normalize(payload) {
  if (!payload || !Array.isArray(payload.data) || payload.data.length === 0) {
    throw new Error('catalog must contain a non-empty data array');
  }
  const seen = new Set();
  return payload.data.map((row, index) => {
    if (!row || typeof row.id !== 'string' || !row.id.trim()) throw new Error('catalog row ' + index + ' has no id');
    if (seen.has(row.id)) throw new Error('duplicate model id: ' + row.id);
    seen.add(row.id);
    if (!Array.isArray(row.supported_endpoints) || row.supported_endpoints.length === 0) {
      throw new Error('catalog model ' + row.id + ' has no supported_endpoints');
    }
    const formats = [];
    for (const endpoint of row.supported_endpoints) {
      const format = ({
        '/chat/completions': 'FormatOpenAI',
        '/responses': 'FormatOpenAIResponses',
        '/messages': 'FormatClaude',
      })[endpoint];
      if (!format) throw new Error('unknown endpoint ' + endpoint + ' on ' + row.id);
      if (!formats.includes(format)) formats.push(format);
    }
    const target = formats.includes('FormatOpenAI') ? 'FormatOpenAI' : formats[0];
    const contextLength = Number(row.context_length);
    if (!Number.isSafeInteger(contextLength) || contextLength <= 0) {
      throw new Error('catalog model ' + row.id + ' has invalid context_length');
    }
    return { id: row.id, target, formats, contextLength };
  });
}

function render(models) {
  const lines = [
    'package providers', '',
    '// Code generated from the live CommandCode Provider API catalogue, snapshot 2026-12-16. DO NOT EDIT.',
    '// Regenerate: tmp=$(mktemp) && node scripts/gen-commandcode-goat-catalog.mjs [--input path] > "$tmp" && gofmt -w "$tmp" && mv "$tmp" internal/providers/commandcode_goat_catalog.go', '',
    '// commandcodeGoatModels is the provider catalogue in feed order.',
    'var commandcodeGoatModels = []string{',
    ...models.map(({ id }) => '\t' + JSON.stringify(id) + ','), '}', '',
    '// commandcodeGoatModelFormats mirrors supported_endpoints in the feed.',
    'var commandcodeGoatModelFormats = map[string]ModelFormats{',
    ...models.map(({ id, target, formats }) => '\t' + JSON.stringify(id) + ': {TargetFormat: ' + target + ', SupportedFormats: []string{' + formats.join(', ') + '}},'), '}', '',
    '// commandcodeGoatContextWindows mirrors context_length in the feed.',
    'var commandcodeGoatContextWindows = map[string]int{',
    ...models.map(({ id, contextLength }) => '\t' + JSON.stringify(id) + ': ' + contextLength + ','), '}', '',
    'func init() {', '\tProviderModels["commandcode-goat"] = commandcodeGoatModels', '\tProviderModels["cmc-goat"] = commandcodeGoatModels', '}', '',
  ];
  return lines.join('\n');
}

try {
  const args = parseArgs(process.argv.slice(2));
  const models = normalize(await loadPayload(args));
  process.stdout.write(render(models));
} catch (error) {
  console.error(error instanceof Error ? error.message : String(error));
  process.exitCode = 1;
}
