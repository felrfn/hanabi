import { render } from "@testing-library/react";
import { describe, expect, test } from "vitest";
import { RequiredMark } from "./RequiredMark";

describe("RequiredMark", () => {
  test("renders a decorative superscript asterisk", () => {
    const { container } = render(<RequiredMark />);
    const mark = container.querySelector("sup.hb-required-mark");
    expect(mark).not.toBeNull();
    expect(mark).toHaveTextContent("*");
    expect(mark).toHaveAttribute("aria-hidden", "true");
  });
});
