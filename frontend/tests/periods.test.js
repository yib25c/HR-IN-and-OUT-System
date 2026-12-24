import { describe, expect, it } from "vitest";
import { generateMonthLabels, generateWeekLabels } from "@/periods";

describe("period labels", () => {
  it("treats Sunday as the last day of the week", () => {
    expect(generateWeekLabels(2, new Date(2026, 11, 20))).toEqual([
      "2026-12-07 ~ 2026-12-13",
      "2026-12-14 ~ 2026-12-20",
    ]);
  });

  it("does not repeat a month at month end", () => {
    expect(generateMonthLabels(3, new Date(2026, 2, 31))).toEqual(["2026-01", "2026-02", "2026-03"]);
  });
});
