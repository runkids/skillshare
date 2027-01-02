const path = require("path");

function block(value) {
  return { type: "block", value };
}

function convert(mapFields) {
  readStdin().then((input) => {
    const doc = parseMarkdown(input);
    const fields = mapFields(doc) || {};
    const lines = [];

    for (const [key, value] of Object.entries(fields)) {
      if (value == null || value === "") continue;
      if (value.type === "block") {
        lines.push(`${key} = ${tomlBlock(value.value)}`);
        continue;
      }
      lines.push(`${key} = ${tomlString(value)}`);
    }

    process.stdout.write(lines.join("\n") + (lines.length ? "\n" : ""));
  }).catch((err) => {
    process.stderr.write((err && err.message ? err.message : String(err)) + "\n");
    process.exit(1);
  });
}

function parseMarkdown(input) {
  const { frontmatterText, body } = splitFrontmatter(input);
  const relPath = process.env.SS_REL_PATH || "input.md";

  return {
    body,
    frontmatter: parseFrontmatter(frontmatterText),
    relPath,
    stem: path.basename(relPath, path.extname(relPath)),
  };
}

function splitFrontmatter(input) {
  const match = input.match(/^\uFEFF?---\r?\n([\s\S]*?)\r?\n---[ \t]*\r?\n?/);
  if (!match) return { frontmatterText: "", body: input };

  return {
    frontmatterText: match[1],
    body: input.slice(match[0].length),
  };
}

function parseFrontmatter(text) {
  const frontmatter = {};
  const lines = text.split(/\r?\n/);
  while (lines.length) {
    const match = lines.shift().match(/^(\s*)([A-Za-z0-9_-]+)\s*:\s*(.*?)\s*$/);
    if (!match) continue;
    const [, indent, key, value] = match;
    const header = value.match(/^([|>])[-+]?([1-9]?)[-+]?(?:\s+#.*)?$/);
    frontmatter[key] = header
      ? readBlockScalar(header[1], Number(header[2]), indent.length, lines)
      : stripQuotes(value);
  }
  return frontmatter;
}

// readBlockScalar takes the lines of a YAML `|` or `>` block off lines: the blank
// ones and those indented deeper than the key. Trailing newlines are dropped.
// extraIndent is the digit of a header such as `|2`, or 0 to use the first line's.
function readBlockScalar(style, extraIndent, keyIndent, lines) {
  const end = lines.findIndex((line) => line.trim() && line.search(/\S/) <= keyIndent);
  const taken = lines.splice(0, end < 0 ? lines.length : end);
  const spaces = (line) => line.length - line.trimStart().length;
  const indent = extraIndent ? keyIndent + extraIndent : spaces(taken.find((line) => line.trim()) || "");
  const text = taken.map((line) => line.slice(Math.min(indent, spaces(line)))).join("\n").trimEnd();
  if (style === "|") return text;
  // `>` joins lines with a space, except around blank and more indented lines.
  return text.replace(/^(\S.*)\n(\n*)(?=\S)/gm, (_, line, blank) => line + (blank || " "));
}

function stripQuotes(value) {
  if (value.length < 2) return value;
  const first = value[0];
  const last = value[value.length - 1];
  if ((first === `"` && last === `"`) || (first === `'` && last === `'`)) {
    return value.slice(1, -1);
  }
  return value;
}

function tomlString(value) {
  // JSON basic-string escaping is a valid subset of TOML basic strings and,
  // unlike a hand-rolled escape of just \ and ", also handles control
  // characters (newlines, tabs, etc.) that would otherwise produce invalid TOML.
  return JSON.stringify(String(value));
}

function tomlBlock(value) {
  const text = String(value).replace(/\n+$/, "");
  // ''' strings have no escapes, so text with \ or """ needs none there.
  if (!/\\|"""/.test(text)) return `"""\n${text}\n"""`;
  if (!text.includes(`'''`)) return `'''\n${text}\n'''`;
  return `"""\n${text.replace(/\\/g, "\\\\").replace(/"""/g, `""\\"`)}\n"""`;
}

function readStdin() {
  return new Promise((resolve) => {
    let data = "";
    process.stdin.setEncoding("utf8");
    process.stdin.on("data", (chunk) => (data += chunk));
    process.stdin.on("end", () => resolve(data));
  });
}

module.exports = { block, convert };
