import { verifyBuildInput } from "./build-snapshot.ts";

/** Check the actual build input before handing control to an uploader. No policy overrides. */
export function releasePreview(dataDir: string, upload: () => void): void {
  verifyBuildInput(dataDir, true);
  upload();
}
