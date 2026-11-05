/**
 * The only cf CLI argument lists used for production upload and rollback. Both deploy entry points import these,
 * and CI (scripts/check-cf-flags.ts) checks every flag against the locked CLI's own --help.
 *
 * cf 0.15.0 `deploy` has no provisioning flag. Nothing is provisioned here anyway: cloudflare.config.ts declares
 * only three secret bindings (no KV/D1/R2/queues), and the sealed prebuilt output is uploaded as-is.
 */
export const PRODUCTION_WORKER="naukri247-preview";
export const deployArgs=(secretsFile:string)=>["deploy","--prebuilt","--mode","production","--secrets-file",secretsFile];
export const rollbackArgs=(version:string)=>["workers","deployments","create","--worker",PRODUCTION_WORKER,"--strategy","percentage","--versions",JSON.stringify([{version_id:version,percentage:100}])];
