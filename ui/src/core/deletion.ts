import type { IntlShape } from "react-intl";

export type DeletionOutcome = "deleted" | "archived";

export type DeleteResult = {
  outcome: DeletionOutcome;
};

export function deletionOutcomeMessage(intl: IntlShape, outcome: DeletionOutcome) {
  return intl.formatMessage({
    id: outcome === "archived" ? "common.deleteOutcomeArchived" : "common.deleteOutcomeDeleted",
  });
}
