import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { LocaleProvider } from "src/core/i18n";
import { afterEach, describe, expect, test, vi } from "vitest";
import { SetupPage } from "./SetupPage";

const defaults = {
  configured: false,
  data_dir: "/var/lib/hanabi",
  config_dir: "/etc/hanabi",
  database_path: "/var/lib/hanabi/hanabi.db",
  default_media_root: "/var/lib/hanabi/media",
  default_credential_key_file: "/etc/hanabi/credential.key",
};

function renderSetup() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <LocaleProvider>
      <QueryClientProvider client={client}>
        <MemoryRouter>
          <SetupPage />
        </MemoryRouter>
      </QueryClientProvider>
    </LocaleProvider>,
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("SetupPage paths", () => {
  test("allows editing paths and restoring defaults", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => {
        return new Response(JSON.stringify(defaults), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }),
    );
    renderSetup();
    const media = (await screen.findByLabelText(/Media root/)) as HTMLInputElement;
    const key = screen.getByLabelText(/Credential master key file/) as HTMLInputElement;
    await waitFor(() => expect(media.value).toBe(defaults.default_media_root));
    expect(key.value).toBe(defaults.default_credential_key_file);
    expect(media).not.toHaveAttribute("readonly");
    expect(key).not.toHaveAttribute("readonly");

    const resetPaths = screen.getByRole("button", { name: "Reset paths to defaults" });
    expect(resetPaths).toBeDisabled();
    fireEvent.change(media, { target: { value: "/srv/hanabi/media" } });
    fireEvent.change(key, { target: { value: "/srv/hanabi/credential.key" } });
    expect(resetPaths).toBeEnabled();
    fireEvent.click(resetPaths);
    expect(media.value).toBe(defaults.default_media_root);
    expect(key.value).toBe(defaults.default_credential_key_file);
  });

  test("restores one field with its default button", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => {
        return new Response(JSON.stringify(defaults), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }),
    );
    renderSetup();
    const media = (await screen.findByLabelText(/Media root/)) as HTMLInputElement;
    await waitFor(() => expect(media.value).toBe(defaults.default_media_root));
    fireEvent.change(media, { target: { value: "/srv/hanabi/media" } });
    const defaultButtons = screen.getAllByRole("button", { name: "Use default" });
    fireEvent.click(defaultButtons[0]);
    expect(media.value).toBe(defaults.default_media_root);
  });
});
