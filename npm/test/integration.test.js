#!/usr/bin/env node

"use strict";

const { execFileSync } = require("child_process");
const crypto = require("crypto");
const path = require("path");
const fs = require("fs");
const os = require("os");
const assert = require("assert");
const { getBinaryName } = require("../index.js");

const ROOT = path.resolve(__dirname, "..");
const INDEX = path.join(ROOT, "index.js");
const BIN = path.join(ROOT, "bin");
const CHECKSUMS = path.join(ROOT, "checksums.json");

function runWrapper(args, opts) {
  return execFileSync(process.execPath, [INDEX, ...args], {
    stdio: "pipe",
    ...opts,
  }).toString();
}

function sha256(content) {
  return crypto.createHash("sha256").update(content).digest("hex");
}

const SKIP = process.platform === "win32";

async function main() {
  if (SKIP) {
    console.log("skipped (windows runner)");
    return;
  }

  const binaryName = getBinaryName();
  const stubPath = path.join(BIN, binaryName);

  const hadChecksums = fs.existsSync(CHECKSUMS);
  const savedChecksums = hadChecksums ? fs.readFileSync(CHECKSUMS) : null;
  const hadStub = fs.existsSync(stubPath);
  const savedStub = hadStub ? fs.readFileSync(stubPath) : null;
  const savedStubMode = hadStub ? fs.statSync(stubPath).mode : null;

  fs.mkdirSync(BIN, { recursive: true });

  try {
    // Ensure a clean state: no stub binary present.
    try {
      fs.unlinkSync(stubPath);
    } catch {}

    // 1. postinstall must succeed without a binary present.
    runWrapper(["--postinstall"]);

    // 2. Running without a binary must produce a clear error.
    try {
      runWrapper([]);
      assert.fail("expected wrapper to fail when no binary exists");
    } catch (err) {
      const output = (err.stdout || "") + (err.stderr || "");
      assert.match(output, /Binary not found/, "expected 'Binary not found' error");
    }

    // 3. postinstall must restore executable permissions on a non-executable binary.
    const okStub = "#!/bin/sh\necho wrapper-ok:$1\n";
    fs.writeFileSync(stubPath, okStub, { mode: 0o644 });
    fs.chmodSync(stubPath, 0o644);
    runWrapper(["--postinstall"]);
    fs.accessSync(stubPath, fs.constants.X_OK);

    // 4. With a matching SHA-256 checksum, args must be forwarded and exit 0.
    fs.writeFileSync(
      CHECKSUMS,
      JSON.stringify({ [binaryName]: sha256(okStub) }, null, 2) + "\n",
    );
    const out = runWrapper(["--stub-flag"]);
    assert.match(out, /wrapper-ok:--stub-flag/, "expected stub to forward args");

    // 5. With a mismatched SHA-256 checksum, integrity verification must fail.
    fs.writeFileSync(
      CHECKSUMS,
      JSON.stringify({ [binaryName]: "0".repeat(64) }, null, 2) + "\n",
    );
    try {
      runWrapper([]);
      assert.fail("expected wrapper to fail on checksum mismatch");
    } catch (err) {
      const output = (err.stdout || "") + (err.stderr || "");
      assert.match(
        output,
        /Binary integrity check failed/,
        "expected 'Binary integrity check failed' error",
      );
    }

    // 6. Non-zero exit codes from the binary must be propagated as-is.
    fs.writeFileSync(CHECKSUMS, "{}\n");
    fs.writeFileSync(stubPath, "#!/bin/sh\nexit 42\n", { mode: 0o755 });
    try {
      runWrapper([]);
      assert.fail("expected wrapper to propagate non-zero exit code");
    } catch (err) {
      assert.strictEqual(err.status, 42, "expected exit code 42");
    }

    // 7. Signal termination must exit non-zero (128 + signal), not 0.
    fs.writeFileSync(stubPath, "#!/bin/sh\nkill -TERM $$\n", { mode: 0o755 });
    try {
      runWrapper([]);
      assert.fail("expected wrapper to exit non-zero when child is killed by SIGTERM");
    } catch (err) {
      const expected = 128 + os.constants.signals.SIGTERM;
      assert.strictEqual(err.status, expected, `expected exit code ${expected}`);
    }
  } finally {
    if (hadChecksums) {
      fs.writeFileSync(CHECKSUMS, savedChecksums);
    } else {
      try {
        fs.unlinkSync(CHECKSUMS);
      } catch {}
    }

    if (hadStub) {
      fs.writeFileSync(stubPath, savedStub);
      fs.chmodSync(stubPath, savedStubMode);
    } else {
      try {
        fs.unlinkSync(stubPath);
      } catch {}
    }
  }

  console.log("all integration checks passed");
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
