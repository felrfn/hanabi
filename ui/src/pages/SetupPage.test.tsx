import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { LocaleProvider } from "src/core/i18n";
import { LOCALE_STORAGE_KEY } from "src/core/locales";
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

function renderSetup(storedLocale?: string) {
  if (storedLocale) window.localStorage.setItem(LOCALE_STORAGE_KEY, storedLocale);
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

function stubSetupStatus() {
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => {
      return new Response(JSON.stringify(defaults), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }),
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("SetupPage language", () => {
  test("asks for a language before showing setup on first visit", async () => {
    stubSetupStatus();
    renderSetup();
    expect(screen.getByRole("heading", { name: "Choose your language" })).toBeInTheDocument();
    expect(screen.queryByLabelText(/Workspace name/)).not.toBeInTheDocument();

    const select = screen.getByRole("combobox", { name: "Choose your language" });
    expect(select.tagName).toBe("SELECT");
    fireEvent.change(select, { target: { value: "id-ID" } });
    expect(screen.getByRole("heading", { name: "Pilih bahasa" })).toBeInTheDocument();
    expect(window.localStorage.getItem(LOCALE_STORAGE_KEY)).toBe("id-ID");

    const next = screen.getByRole("button", { name: "Lanjutkan" });
    expect(next).toHaveTextContent(">");
    fireEvent.click(next);
    expect(await screen.findByLabelText(/Nama workspace/)).toBeInTheDocument();
  });

  test("skips the chooser when a language is stored and allows changing it", async () => {
    stubSetupStatus();
    renderSetup("en-US");
    await screen.findByLabelText(/Workspace name/);
    expect(
      screen.queryByRole("combobox", { name: "Choose your language" }),
    ).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Change language" }));
    expect(screen.getByRole("heading", { name: "Choose your language" })).toBeInTheDocument();
    fireEvent.change(screen.getByRole("combobox", { name: "Choose your language" }), {
      target: { value: "id-ID" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Kembali ke setup" }));
    expect(await screen.findByLabelText(/Nama workspace/)).toBeInTheDocument();
    const submit = screen.getByRole("button", { name: "Selesaikan setup" });
    expect(submit).toHaveTextContent(">");
  });
});

describe("SetupPage paths", () => {
  test("allows editing paths and restoring defaults", async () => {
    stubSetupStatus();
    renderSetup("en-US");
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
    stubSetupStatus();
    renderSetup("en-US");
    const media = (await screen.findByLabelText(/Media root/)) as HTMLInputElement;
    await waitFor(() => expect(media.value).toBe(defaults.default_media_root));
    fireEvent.change(media, { target: { value: "/srv/hanabi/media" } });
    const defaultButtons = screen.getAllByRole("button", { name: "Use default" });
    fireEvent.click(defaultButtons[0]);
    expect(media.value).toBe(defaults.default_media_root);
  });
});
