export function Avatar({ src, name, size = 40 }: { src?: string; name: string; size?: number }) {
  const label = name.trim();
  const initials =
    label
      .split(/\s+/)
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase() ?? "")
      .join("") || "?";
  return (
    <span
      className="hb-avatar"
      style={{ height: size, width: size, fontSize: Math.max(11, size * 0.36) }}
      aria-hidden="true"
    >
      {src ? <img src={src} alt="" /> : <span>{initials}</span>}
    </span>
  );
}
