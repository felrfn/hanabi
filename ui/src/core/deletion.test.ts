import type { IntlShape } from "react-intl";
import { describe, expect, it } from "vitest";
import { deletionOutcomeMessage } from "./deletion";

const intl = {
  formatMessage: ({ id }: { id: string }) => id,
} as unknown as IntlShape;

describe("deletionOutcomeMessage", () => {
  it("maps outcomes to distinct localized message keys", () => {
    expect(deletionOutcomeMessage(intl, "deleted")).toBe("common.deleteOutcomeDeleted");
    expect(deletionOutcomeMessage(intl, "archived")).toBe("common.deleteOutcomeArchived");
  });
});
