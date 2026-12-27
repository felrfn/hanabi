import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, test } from "vitest";
import { TimeZoneProvider, useTimeZone } from "./timezone";

function Probe() {
  const { preference, timeZone, setPreference } = useTimeZone();
  return (
    <div>
      <span data-testid="preference">{preference}</span>
      <span data-testid="zone">{timeZone}</span>
      <button type="button" onClick={() => setPreference("Invalid/Zone")}>
        invalid
      </button>
      <button type="button" onClick={() => setPreference("Asia/Shanghai")}>
        shanghai
      </button>
    </div>
  );
}

function renderProbe() {
  return render(
    <TimeZoneProvider>
      <Probe />
    </TimeZoneProvider>,
  );
}

describe("TimeZoneProvider", () => {
  test("normalizes invalid stored preferences to the browser timezone", () => {
    window.localStorage.setItem("hanabi.timezone", "Invalid/Zone");
    renderProbe();
    expect(screen.getByTestId("preference")).toHaveTextContent("browser");
    expect(window.localStorage.getItem("hanabi.timezone")).toBe("browser");
  });

  test("stores custom zones and rejects invalid updates", () => {
    renderProbe();
    fireEvent.click(screen.getByRole("button", { name: "shanghai" }));
    expect(screen.getByTestId("preference")).toHaveTextContent("Asia/Shanghai");
    expect(screen.getByTestId("zone")).toHaveTextContent("Asia/Shanghai");
    expect(window.localStorage.getItem("hanabi.timezone")).toBe("Asia/Shanghai");

    fireEvent.click(screen.getByRole("button", { name: "invalid" }));
    expect(screen.getByTestId("preference")).toHaveTextContent("browser");
    expect(window.localStorage.getItem("hanabi.timezone")).toBe("browser");
  });
});
