import { readFileSync } from "node:fs";
import { expect } from "./ci-test.ts";

// Compare calendar dates, independently of the Worker's elapsed-time arithmetic.
const india = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Asia/Kolkata", year: "numeric", month: "2-digit", day: "2-digit",
});
const day = (time: number) => Date.parse(india.format(time)) / 86_400_000;

export function confirmationFixture() {
  // JobSeed's UPDATE RETURNING, including the row the API must never serve.
  const seed: Record<"setup" | "9001" | "9002" | "9027", string> =
    JSON.parse(readFileSync("../api/target/confirmation-seed.json", "utf8"));
  const setup = Date.parse(seed.setup);
  const start = Date.parse(india.format(setup) + "T00:00:00+05:30");
  const midnight = start + 86_400_000;
  const ages = (read: number) => (["9001", "9002", "9027"] as const)
    .map(id => day(read) - day(Date.parse(seed[id])));
  expect(ages(setup)).toEqual([2, 4, 8]);
  expect(ages(midnight - 1)).toEqual([2, 4, 8]);
  expect(ages(midnight)).toEqual([3, 5, 9]);
  return { seed, midnight, ages };
}
