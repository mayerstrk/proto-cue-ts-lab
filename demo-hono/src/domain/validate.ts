import { execFile } from "node:child_process";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { promisify } from "node:util";
import type { CreateOfferRequest } from "./index.js";

const execFileAsync = promisify(execFile);
const schemaPath = resolve(
  process.cwd(),
  "../shared-domain-package/cue/cuetsy.cue",
);

export async function validateCreateOfferRequest(
  input: unknown,
): Promise<CreateOfferRequest> {
  const dir = await mkdtemp(join(tmpdir(), "demo-hono-cue-"));
  const jsonPath = join(dir, "request.json");
  await writeFile(jsonPath, JSON.stringify(input, null, 2));
  try {
    await execFileAsync("cue", [
      "vet",
      schemaPath,
      jsonPath,
      "-d",
      "CreateOfferRequest",
    ]);
  } catch (error) {
    throw new Error(`cue validation failed: ${String(error)}`);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
  return input as CreateOfferRequest;
}
