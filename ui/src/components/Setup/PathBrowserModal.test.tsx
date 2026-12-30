import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { LocaleProvider } from "src/core/i18n";
import { afterEach, describe, expect, test, vi } from "vitest";
import { PathBrowserModal } from "./PathBrowserModal";

function renderModal(props: Partial<Parameters<typeof PathBrowserModal>[0]> = {}) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const onSelect = vi.fn();
  const onHide = vi.fn();
  render(
    <LocaleProvider>
      <QueryClientProvider client={client}>
        <PathBrowserModal
          mode="directory"
          title="Choose folder"
          initialPath="/root"
          onSelect={onSelect}
          onHide={onHide}
          {...props}
        />
      </QueryClientProvider>
    </LocaleProvider>,
  );
  return { onSelect, onHide };
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("PathBrowserModal", () => {
  test("browses folders and selects a directory", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = new URL(String(input), "http://localhost");
        const path = url.searchParams.get("path");
        const payload =
          path === "/root"
            ? {
                path: "/root",
                parent: "/",
                directories: [{ name: "photos", path: "/root/photos", symlink: false }],
              }
            : { path: "/root/photos", parent: "/root", directories: [] };
        return new Response(JSON.stringify(payload), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }),
    );
    const { onSelect } = renderModal();
    const photos = await screen.findByRole("button", { name: "photos" });
    fireEvent.click(photos);
    await screen.findByText("No subfolders.");
    const useFolder = screen.getByRole("button", { name: "Use this folder" });
    await waitFor(() => expect(useFolder).toBeEnabled());
    fireEvent.click(useFolder);
    expect(onSelect).toHaveBeenCalledWith("/root/photos");
  });

  test("selects a key file name inside the chosen folder", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = new URL(String(input), "http://localhost");
        const path = url.searchParams.get("path");
        return new Response(JSON.stringify({ path, parent: "/", directories: [] }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }),
    );
    const { onSelect } = renderModal({
      mode: "file",
      initialPath: "/root/photos",
      initialFilename: "my.key",
    });
    await screen.findByText("No subfolders.");
    const useFile = screen.getByRole("button", { name: "Use this file" });
    await waitFor(() => expect(useFile).toBeEnabled());
    fireEvent.click(useFile);
    expect(onSelect).toHaveBeenCalledWith("/root/photos/my.key");
  });
});
