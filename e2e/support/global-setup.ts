import { execFileSync } from "node:child_process";
import { resolve } from "node:path";
import { setTimeout as delay } from "node:timers/promises";

const projectRoot = resolve(process.cwd(), "..");
const composeFile = "e2e/compose.yaml";
const projectName = `study-social-e2e-${process.pid}`;
const healthURL = "http://127.0.0.1:18080/health";
const frontendURL = "http://127.0.0.1:15173";

function runCompose(args: string[]) {
  execFileSync(
    "docker",
    ["compose", "-p", projectName, "-f", composeFile, ...args],
    {
      cwd: projectRoot,
      stdio: "inherit",
    },
  );
}

export default async function globalSetup() {
  process.env.STUDY_SOCIAL_E2E_PROJECT = projectName;

  try {
    runCompose(["up", "--build", "-d"]);
    for (let attempt = 0; attempt < 120; attempt += 1) {
      try {
        const [backendResponse, frontendResponse] = await Promise.all([
          fetch(healthURL),
          fetch(frontendURL),
        ]);
        if (backendResponse.ok && frontendResponse.ok) return;
      } catch {
        // The containers may still be starting.
      }
      await delay(1_000);
    }

    throw new Error("E2E backend did not become healthy within 120 seconds");
  } catch (error) {
    try {
      runCompose(["down", "--volumes", "--remove-orphans"]);
    } catch {
      // Preserve the startup error; Docker reports cleanup details in its output.
    }
    throw error;
  }
}
