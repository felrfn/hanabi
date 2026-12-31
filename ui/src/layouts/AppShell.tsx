import {
  faBoxArchive,
  faCalendarDays,
  faClockRotateLeft,
  faFileLines,
  faGauge,
  faGear,
  faLink,
  faListCheck,
  faRightFromBracket,
  faShieldHalved,
  faUserGroup,
} from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useIntl } from "react-intl";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import { ThemeToggle } from "src/components/Shared/ThemeToggle/ThemeToggle";
import { UpdateNotice } from "src/components/Shared/UpdateNotice";
import { apiJSON, getSession, setCsrfToken } from "src/core/api";
import { useTheme } from "src/core/theme";

const navItems = [
  { to: "/", key: "nav.dashboard", icon: faGauge, end: true },
  { to: "/content", key: "nav.content", icon: faFileLines },
  { to: "/tasks", key: "nav.tasks", icon: faListCheck },
  { to: "/calendar", key: "nav.calendar", icon: faCalendarDays },
  { to: "/accounts", key: "nav.accounts", icon: faUserGroup },
  { to: "/links", key: "nav.links", icon: faLink },
  { to: "/moderation", key: "nav.moderation", icon: faShieldHalved },
  { to: "/history", key: "nav.history", icon: faClockRotateLeft },
  { to: "/archive", key: "nav.archive", icon: faBoxArchive },
  { to: "/settings", key: "nav.settings", icon: faGear },
];

const titleByPath: Record<string, string> = {
  "/": "nav.dashboard",
  "/content": "nav.content",
  "/tasks": "nav.tasks",
  "/calendar": "nav.calendar",
  "/accounts": "nav.accounts",
  "/links": "nav.links",
  "/moderation": "nav.moderation",
  "/history": "nav.history",
  "/archive": "nav.archive",
  "/settings": "nav.settings",
};

export function AppShell() {
  const intl = useIntl();
  const { effective } = useTheme();
  const location = useLocation();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const session = useQuery({ queryKey: ["session"], queryFn: getSession });
  const username = session.data?.authenticated ? session.data.username : "";
  const logout = useMutation({
    mutationFn: () => apiJSON("/api/v1/auth/logout", "POST", {}),
    onSuccess: async () => {
      const next = await getSession();
      setCsrfToken(next.csrf_token);
      queryClient.clear();
      navigate("/login", { replace: true });
    },
  });
  const titleKey = location.pathname.endsWith("/posting")
    ? "posting.title"
    : location.pathname.startsWith("/accounts")
      ? "nav.accounts"
      : location.pathname.startsWith("/content")
        ? "nav.content"
        : location.pathname.startsWith("/links")
          ? "nav.links"
          : location.pathname.startsWith("/moderation")
            ? "nav.moderation"
            : location.pathname.startsWith("/distributions")
              ? "distribution.title"
              : (titleByPath[location.pathname] ?? "nav.dashboard");

  return (
    <div className="hb-shell">
      <aside className="hb-sidebar">
        <div className="hb-sidebar__brand">
          <img
            className="hb-sidebar__brand-icon"
            src={effective === "dark" ? "/icons/hanabi-icon-dark.svg" : "/icons/hanabi-icon.svg"}
            alt=""
            aria-hidden="true"
          />
          <span>{intl.formatMessage({ id: "app.name" })}</span>
        </div>
        <nav className="hb-sidebar__nav" aria-label={intl.formatMessage({ id: "app.name" })}>
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              className={({ isActive }) => `hb-nav-link ${isActive ? "is-active" : ""}`}
            >
              <FontAwesomeIcon icon={item.icon} aria-hidden="true" />
              <span>{intl.formatMessage({ id: item.key })}</span>
            </NavLink>
          ))}
        </nav>
      </aside>
      <div className="hb-main">
        <header className="hb-topbar">
          <h1>{intl.formatMessage({ id: titleKey })}</h1>
          <div className="hb-topbar__actions">
            <UpdateNotice />
            <ThemeToggle />
            <span className="hb-account" title={intl.formatMessage({ id: "shell.accountLabel" })}>
              {username}
            </span>
            <button
              type="button"
              className="hb-icon-button"
              aria-label={intl.formatMessage({ id: "shell.logout" })}
              title={intl.formatMessage({ id: "shell.logout" })}
              onClick={() => logout.mutate()}
              disabled={logout.isPending}
            >
              <FontAwesomeIcon icon={faRightFromBracket} aria-hidden="true" />
            </button>
          </div>
        </header>
        <main className="hb-content">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
