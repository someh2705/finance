const { spawn } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");

const root = process.cwd();
const cacheDir = process.env.GOCACHE || path.join(root, ".gocache");
fs.mkdirSync(cacheDir, { recursive: true });

const children = [];
start("backend", "go", ["run", "./backend"], { GOCACHE: cacheDir });
setTimeout(() => {
  start("frontend", "node", ["frontend/server.js"], {});
}, 800);

function start(name, command, args, extraEnv) {
  const child = spawn(command, args, {
    cwd: root,
    env: { ...process.env, ...extraEnv },
    stdio: "inherit",
  });
  children.push(child);
  child.on("exit", (code) => {
    if (code && code !== 0) {
      console.error(`${name} exited with code ${code}`);
      shutdown(code);
    }
  });
  child.on("error", (error) => {
    console.error(`${name}: ${error.message}`);
    shutdown(1);
  });
}

process.on("SIGINT", () => shutdown(0));
process.on("SIGTERM", () => shutdown(0));

function shutdown(code) {
  for (const child of children) {
    if (!child.killed) {
      child.kill();
    }
  }
  process.exit(code);
}
