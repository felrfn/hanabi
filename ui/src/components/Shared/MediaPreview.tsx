export function MediaPreview({
  src,
  mimeType,
  name,
}: {
  src: string;
  mimeType: string;
  name: string;
}) {
  if (mimeType.startsWith("image/")) {
    return <img src={src} alt={name} className="hb-thumb" />;
  }
  if (mimeType.startsWith("video/")) {
    return (
      // biome-ignore lint/a11y/useMediaCaption: user-uploaded media may not include a caption track
      <video
        src={src}
        className="hb-thumb"
        controls
        preload="metadata"
        aria-label={name}
        title={name}
      />
    );
  }
  return <span className="hb-thumb hb-thumb--file">{mimeType || name}</span>;
}
