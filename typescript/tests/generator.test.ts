import { describe, expect, it } from "vitest";
import { generate } from "../src/generator";

describe("generate", () => {
  it("returns empty list for zero runs", () => {
    expect(
      generate({
        existingCrons: [],
        runsPerDay: 0,
        maxRunsPerSlot: 1,
        slotSizeMinutes: 60,
      }),
    ).toEqual([]);
  });

  it("spreads runs across the day", () => {
    expect(
      generate({
        existingCrons: [],
        runsPerDay: 4,
        maxRunsPerSlot: 1,
        slotSizeMinutes: 60,
      }),
    ).toEqual(["0 0 * * *", "0 6 * * *", "0 12 * * *", "0 18 * * *"]);
  });

  it("respects existing crons", () => {
    const crons = generate({
      existingCrons: ["0 0 * * *"],
      runsPerDay: 2,
      maxRunsPerSlot: 1,
      slotSizeMinutes: 60,
    });
    expect(crons).toHaveLength(2);
    expect(crons).not.toContain("0 0 * * *");
  });

  it("errors when capacity is exceeded", () => {
    expect(() =>
      generate({
        existingCrons: [],
        runsPerDay: 25,
        maxRunsPerSlot: 1,
        slotSizeMinutes: 60,
      }),
    ).toThrow();
  });

  it("errors for invalid slot size", () => {
    expect(() =>
      generate({
        existingCrons: [],
        runsPerDay: 1,
        maxRunsPerSlot: 1,
        slotSizeMinutes: 7,
      }),
    ).toThrow();
  });
});
