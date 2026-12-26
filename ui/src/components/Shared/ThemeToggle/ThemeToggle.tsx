import { useIntl } from "react-intl";
import { useTheme } from "src/core/theme";
import "./ThemeToggle.scss";

export function ThemeToggle() {
  const intl = useIntl();
  const { effective, toggle } = useTheme();
  const isDark = effective === "dark";

  return (
    <button
      type="button"
      role="switch"
      aria-checked={isDark}
      aria-label={intl.formatMessage({
        id: isDark ? "themeToggle.enableLight" : "themeToggle.enableDark",
      })}
      className={`hb-theme-toggle ${isDark ? "is-dark" : ""}`}
      onClick={toggle}
    >
      <span className="hb-theme-toggle__track" aria-hidden="true">
        <svg viewBox="0 0 80 32" className="hb-theme-toggle__art">
          <title>Theme toggle illustration</title>
          <defs>
            <clipPath id="hb-theme-capsule">
              <rect width="80" height="32" rx="16" />
            </clipPath>
          </defs>
          <g clipPath="url(#hb-theme-capsule)">
            <rect className="hb-theme-toggle__sky-light" width="80" height="32" />
            <rect className="hb-theme-toggle__sky-dark" width="80" height="32" />
            <g className="hb-theme-toggle__day">
              <circle cx="18" cy="16" r="7" fill="#FACC15" />
              <g fill="#FFFFFF">
                <circle cx="47" cy="19" r="5" />
                <circle cx="54" cy="15" r="6" />
                <circle cx="61" cy="20" r="5" />
                <rect x="46" y="19" width="16" height="6" rx="3" />
              </g>
            </g>
            <g className="hb-theme-toggle__night">
              <circle cx="61" cy="16" r="7" fill="#E5E7EB" />
              <circle cx="58" cy="14" r="2" fill="#0F172A" opacity="0.14" />
              <circle cx="45" cy="9" r="1.2" fill="#FFFFFF" />
              <circle cx="36" cy="18" r="1" fill="#FFFFFF" />
              <circle cx="41" cy="24" r="1.1" fill="#FFFFFF" />
              <circle cx="49" cy="13" r="0.8" fill="#FFFFFF" opacity="0.8" />
            </g>
          </g>
        </svg>
      </span>
    </button>
  );
}
