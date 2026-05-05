const { spawn } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");

const args = process.argv.slice(2);
if (args.length === 0) {
  console.error("Usage: node tools/go.js <go args...>");
  process.exit(1);
}

const cacheDir = process.env.GOCACHE || path.join(process.cwd(), ".gocache");
fs.mkdirSync(cacheDir, { recursive: true });

const child = spawn("go", args, {
  stdio: "inherit",
  env: { ...process.env, GOCACHE: cacheDir },
});

child.on("exit", (code, signal) => {
  if (signal) {
    process.kill(process.pid, signal);
    return;
  }
  process.exit(code ?? 1);
});

child.on("error", (error) => {
  console.error(error.message);
  process.exit(1);
});
