#!/usr/bin/env node
const { block, convert } = require("./md-toml");

convert(({ body, frontmatter }) => ({
  description: frontmatter.description,
  // $0 to $9 are arguments; $150, $1,500 and $1.50 are amounts.
  prompt: block(body.replace(/\$ARGUMENTS\b|\$\d(?!\d|[.,]\d)/g, "{{args}}")),
}));
