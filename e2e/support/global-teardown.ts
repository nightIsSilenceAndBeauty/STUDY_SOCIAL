import { execFileSync } from "node:child_process";
import { resolve } from "node:path";

const projectRoot = resolve(process.cwd(), "..");
const composeFile = "e2e/compose.yaml";

export default async function globalTeardown() {
  const projectName = process.env.STUDY_SOCIAL_E2E_PROJECT;
  if (!projectName) return;

  execFileSync(
    "docker",
    [
      "compose",
      "-p",
      projectName,
      "-f",
      composeFile,
      "down",
      "--volumes",
      "--remove-orphans",
    ],
    { cwd: projectRoot, stdio: "inherit" },
  );
}
