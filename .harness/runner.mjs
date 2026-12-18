import { existsSync } from "node:fs";
import { resolve } from "node:path";
import { runTargetChecks } from "./runtime/target-runner.mjs";

const rootDir = resolve(import.meta.dirname, "..");
const hasGoMod = existsSync(resolve(rootDir, "go.mod"));

const checks = hasGoMod
  ? [
      {
        id: "go-vet",
        cmd: "go",
        args: ["vet", "./..."],
        description: "Run Go static analyzer",
      },
      {
        id: "go-test",
        cmd: "go",
        args: ["test", "-v", "-count=1", "./..."],
        description: "Run Go test suite",
      },
    ]
  : [
      {
        id: "onboarding-baseline",
        cmd: "git",
        args: ["status", "--short"],
        description: "Verify repository baseline before Go module initialization (US-01)",
      },
    ];

const result = await runTargetChecks({
  rootDir,
  objective: hasGoMod
    ? "Validate gatekeeper Go build, vet, and tests"
    : "Validate gatekeeper harness onboarding baseline",
  workMode: hasGoMod ? "validation" : "onboarding",
  toolVersionProbes: [
    { id: "go", cmd: "go", args: ["version"] },
    { id: "docker", cmd: "docker", args: ["--version"] },
    { id: "git", cmd: "git", args: ["--version"] },
  ],
  checks,
  serviceName: "gatekeeper",
});

console.log(JSON.stringify({ runId: result.runId, status: result.status, runDir: result.runDir }, null, 2));
if (result.status === "failed") {
  process.exitCode = 1;
}
