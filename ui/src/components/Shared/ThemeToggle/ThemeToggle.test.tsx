import { fireEvent, render, screen } from "@testing-library/react";
import { LocaleProvider } from "src/core/i18n";
import { ThemeProvider } from "src/core/theme";
import { describe, expect, test } from "vitest";
import { ThemeToggle } from "./ThemeToggle";

function renderToggle() {
  return render(
    <LocaleProvider>
      <ThemeProvider>
        <ThemeToggle />
      </ThemeProvider>
    </LocaleProvider>,
  );
}

describe("ThemeToggle", () => {
  test("is an accessible switch and toggles manual theme", () => {
    renderToggle();
    const toggle = screen.getByRole("switch", { name: "Enable dark mode" });
    expect(toggle).toHaveAttribute("aria-checked", "false");
    fireEvent.click(toggle);
    expect(toggle).toHaveAttribute("aria-checked", "true");
    expect(toggle).toHaveAccessibleName("Enable light mode");
    expect(window.localStorage.getItem("hanabi.theme")).toBe("dark");
    expect(document.documentElement.getAttribute("data-bs-theme")).toBe("dark");
  });

  test("starts from stored preference", () => {
    window.localStorage.setItem("hanabi.theme", "dark");
    renderToggle();
    expect(screen.getByRole("switch")).toHaveAttribute("aria-checked", "true");
  });
});
