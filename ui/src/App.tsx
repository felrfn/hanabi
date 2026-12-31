import { QueryClient, QueryClientProvider, useQuery } from "@tanstack/react-query";
import { BrowserRouter, Navigate, Outlet, Route, Routes } from "react-router-dom";
import { getSession } from "src/core/api";
import { LocaleProvider } from "src/core/i18n";
import { ThemeProvider } from "src/core/theme";
import { TimeZoneProvider } from "src/core/timezone";
import { AppShell } from "src/layouts/AppShell";
import { AccountDetailPage } from "src/pages/AccountDetailPage";
import { AccountFormPage } from "src/pages/AccountFormPage";
import { AccountsPage } from "src/pages/AccountsPage";
import { ArchivePage } from "src/pages/ArchivePage";
import { CalendarPage } from "src/pages/CalendarPage";
import { ContentDetailPage } from "src/pages/ContentDetailPage";
import { ContentFormPage } from "src/pages/ContentFormPage";
import { ContentListPage } from "src/pages/ContentListPage";
import { DashboardPage } from "src/pages/DashboardPage";
import { DistributionDetailPage } from "src/pages/DistributionDetailPage";
import { HistoryPage } from "src/pages/HistoryPage";
import { LinkDetailPage } from "src/pages/LinkDetailPage";
import { LinksPage } from "src/pages/LinksPage";
import { LoginPage } from "src/pages/LoginPage";
import { ModerationDetailPage } from "src/pages/ModerationDetailPage";
import { ModerationPage } from "src/pages/ModerationPage";
import { PostingSessionPage } from "src/pages/PostingSessionPage";
import { ReplacementPage } from "src/pages/ReplacementPage";
import { SettingsPage } from "src/pages/SettingsPage";
import { SetupPage } from "src/pages/SetupPage";
import { TasksPage } from "src/pages/TasksPage";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

function ProtectedRoute() {
  const session = useQuery({ queryKey: ["session"], queryFn: getSession });
  if (session.isLoading) return <main className="hb-auth-page">Loading...</main>;
  if (!session.data?.authenticated) return <Navigate to="/login" replace />;
  return <Outlet />;
}

export function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <LocaleProvider>
        <TimeZoneProvider>
          <ThemeProvider>
            <BrowserRouter>
              <Routes>
                <Route path="/setup" element={<SetupPage />} />
                <Route path="/login" element={<LoginPage />} />
                <Route element={<ProtectedRoute />}>
                  <Route element={<AppShell />}>
                    <Route index element={<DashboardPage />} />
                    <Route path="content" element={<ContentListPage />} />
                    <Route path="content/new" element={<ContentFormPage />} />
                    <Route path="content/:contentId" element={<ContentDetailPage />} />
                    <Route path="content/:contentId/edit" element={<ContentFormPage />} />
                    <Route path="content/:contentId/posting" element={<PostingSessionPage />} />
                    <Route path="tasks" element={<TasksPage />} />
                    <Route path="calendar" element={<CalendarPage />} />
                    <Route path="accounts" element={<AccountsPage />} />
                    <Route path="accounts/new" element={<AccountFormPage />} />
                    <Route path="accounts/:profileId" element={<AccountDetailPage />} />
                    <Route path="accounts/:profileId/edit" element={<AccountFormPage />} />
                    <Route path="links" element={<LinksPage />} />
                    <Route path="links/:linkId" element={<LinkDetailPage />} />
                    <Route path="moderation" element={<ModerationPage />} />
                    <Route path="moderation/:caseId" element={<ModerationDetailPage />} />
                    <Route
                      path="moderation/cases/:caseId/replacement"
                      element={<ReplacementPage />}
                    />
                    <Route path="history" element={<HistoryPage />} />
                    <Route path="archive" element={<ArchivePage />} />
                    <Route
                      path="distributions/:distributionId"
                      element={<DistributionDetailPage />}
                    />
                    <Route path="settings" element={<SettingsPage />} />
                  </Route>
                </Route>
                <Route path="*" element={<Navigate to="/" replace />} />
              </Routes>
            </BrowserRouter>
          </ThemeProvider>
        </TimeZoneProvider>
      </LocaleProvider>
    </QueryClientProvider>
  );
}
