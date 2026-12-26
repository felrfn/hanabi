import fs from "node:fs";
import path from "node:path";

const localesDir = path.resolve("src/locales");
const files = fs
  .readdirSync(localesDir)
  .filter((name) => name.endsWith(".json"))
  .sort();
const errors = [];
const warnings = [];
const sourceCode = "en-US";

if (!files.includes(`${sourceCode}.json`)) {
  errors.push(`Missing source locale ${sourceCode}.json`);
}

const parsed = new Map();
for (const file of files) {
  const fullPath = path.join(localesDir, file);
  let json;
  try {
    json = JSON.parse(fs.readFileSync(fullPath, "utf8"));
  } catch (error) {
    errors.push(`${file}: invalid JSON (${error.message})`);
    continue;
  }
  const code = file.replace(/\.json$/, "");
  if (json.locale !== code) errors.push(`${file}: locale metadata must equal ${code}`);
  if (!/^[a-z]{2,3}(-[A-Z]{2})?$/.test(code)) errors.push(`${file}: locale code is not BCP 47`);
  if (!json.name || typeof json.name !== "string") errors.push(`${file}: missing name`);
  if (json.direction !== "ltr" && json.direction !== "rtl") {
    errors.push(`${file}: direction must be ltr or rtl`);
  }
  if (!json.messages || typeof json.messages !== "object" || Array.isArray(json.messages)) {
    errors.push(`${file}: messages must be an object`);
    continue;
  }
  for (const [key, value] of Object.entries(json.messages)) {
    if (typeof value !== "string" || value.length === 0) {
      errors.push(`${file}: message ${key} must be a non-empty string`);
    }
  }
  parsed.set(code, json);
}

const source = parsed.get(sourceCode);
if (source) {
  const sourceKeys = new Set(Object.keys(source.messages));
  for (const [code, json] of parsed) {
    const keys = new Set(Object.keys(json.messages));
    for (const key of keys) {
      if (!sourceKeys.has(key)) errors.push(`${code}: unknown key ${key}`);
    }
    for (const key of sourceKeys) {
      if (!keys.has(key)) warnings.push(`${code}: missing translation for ${key}`);
    }
    for (const key of keys) {
      if (!sourceKeys.has(key)) continue;
      const expected = placeholders(source.messages[key]);
      const actual = placeholders(json.messages[key]);
      if (expected.join(",") !== actual.join(",")) {
        errors.push(`${code}: placeholder mismatch for ${key}`);
      }
    }
  }
}

function placeholders(message) {
  return [...message.matchAll(/\{([a-zA-Z0-9_]+)/g)].map((match) => match[1]).sort();
}

for (const warning of warnings) console.warn(`warning: ${warning}`);
for (const error of errors) console.error(`error: ${error}`);
if (errors.length > 0) {
  process.exit(1);
}
console.log(`Checked ${parsed.size} locale files: ${warnings.length} warnings, 0 errors`);
