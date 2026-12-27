import { render, screen } from "@testing-library/react";
import { describe, expect, test } from "vitest";
import { MediaPreview } from "./MediaPreview";

describe("MediaPreview", () => {
  test("renders images, videos, and other files appropriately", () => {
    const { rerender } = render(
      <MediaPreview src="/media/photo.jpg" mimeType="image/jpeg" name="photo.jpg" />,
    );
    expect(screen.getByRole("img", { name: "photo.jpg" })).toHaveAttribute(
      "src",
      "/media/photo.jpg",
    );

    rerender(<MediaPreview src="/media/clip.mp4" mimeType="video/mp4" name="clip.mp4" />);
    const video = screen.getByLabelText("clip.mp4");
    expect(video.tagName).toBe("VIDEO");
    expect(video).toHaveAttribute("src", "/media/clip.mp4");

    rerender(<MediaPreview src="/media/doc.pdf" mimeType="application/pdf" name="doc.pdf" />);
    expect(screen.getByText("application/pdf")).toBeInTheDocument();
  });
});
