import { BrowserRouter, Navigate, Route, Routes } from "react-router";
import { AppLayout } from "./components/layout/AppLayout/AppLayout";
import { ReaderLayout } from "./components/layout/ReaderLayout/ReaderLayout";
import { ProtectedRoute } from "./components/ProtectedRoute/ProtectedRoute";
import { SiteGate } from "./components/SiteGate/SiteGate";
import {
    AccountPage,
    AdminAuditLogPage,
    AdminGenresPage,
    AdminInvitesPage,
    AdminLayout,
    AdminRolesPage,
    AdminSettingsPage,
    AdminUserPage,
    AdminUsersPage,
    BrowsePage,
    CategoryPage,
    ChapterEditorPage,
    ChapterLinkPage,
    CharacterPage,
    ForgotPasswordPage,
    HomePage,
    LoginPage,
    MediaTypePage,
    NotFoundPage,
    NotificationsPage,
    PostWorkPage,
    RegisterPage,
    ResetPasswordPage,
    SearchPage,
    TwoFactorPage,
    UniverseCharacters,
    UniverseCreatePage,
    UniverseOverview,
    UniversePage,
    UniverseWorks,
    ReaderPage,
    StoryPage,
    VerifyEmailPage,
} from "./pages/lazyPages";

export function AppRoutes() {
    return (
        <SiteGate>
            <Routes>
                <Route element={<AppLayout />}>
                    <Route path="/" element={<HomePage />} />
                    <Route path="/browse" element={<BrowsePage />} />
                    <Route path="/browse/:mediaType" element={<MediaTypePage />} />
                    <Route path="/categories/:categoryId" element={<CategoryPage />} />
                    <Route path="/universes/:universeId" element={<UniversePage />}>
                        <Route index element={<UniverseOverview />} />
                        <Route path="characters" element={<UniverseCharacters />} />
                        <Route path="stories" element={<UniverseWorks />} />
                    </Route>
                    <Route path="/characters/:characterId" element={<CharacterPage />} />
                    <Route path="/chapters/:chapterId" element={<ChapterLinkPage />} />
                    <Route path="/search" element={<SearchPage />} />
                    <Route path="/stories" element={<Navigate to="/browse" replace />} />
                    <Route element={<ProtectedRoute />}>
                        <Route path="/stories/new" element={<PostWorkPage />} />
                        <Route path="/stories/:workId/edit" element={<PostWorkPage />} />
                        <Route path="/stories/:workId/chapters/new" element={<ChapterEditorPage />} />
                        <Route path="/stories/:workId/chapters/:chapterNumber/edit" element={<ChapterEditorPage />} />
                        <Route path="/universes/new" element={<UniverseCreatePage />} />
                    </Route>
                    <Route path="/stories/:workId" element={<StoryPage />} />
                    <Route path="/login" element={<LoginPage />} />
                    <Route path="/login/verify" element={<TwoFactorPage />} />
                    <Route path="/register" element={<RegisterPage />} />
                    <Route path="/forgot-password" element={<ForgotPasswordPage />} />
                    <Route path="/reset-password" element={<ResetPasswordPage />} />
                    <Route path="/verify-email" element={<VerifyEmailPage />} />
                    <Route element={<ProtectedRoute />}>
                        <Route path="/account" element={<AccountPage />} />
                        <Route path="/notifications" element={<NotificationsPage />} />
                    </Route>
                    <Route element={<ProtectedRoute permission="view_admin_panel" />}>
                        <Route path="/admin" element={<AdminLayout />}>
                            <Route element={<ProtectedRoute permission="view_users" />}>
                                <Route path="users" element={<AdminUsersPage />} />
                                <Route path="users/:userId" element={<AdminUserPage />} />
                            </Route>
                            <Route element={<ProtectedRoute permission="view_audit_log" />}>
                                <Route path="audit-log" element={<AdminAuditLogPage />} />
                            </Route>
                            <Route element={<ProtectedRoute permission="manage_roles" />}>
                                <Route path="invites" element={<AdminInvitesPage />} />
                                <Route path="roles" element={<AdminRolesPage />} />
                            </Route>
                            <Route element={<ProtectedRoute permission="manage_settings" />}>
                                <Route path="genres" element={<AdminGenresPage />} />
                                <Route path="settings" element={<AdminSettingsPage />} />
                            </Route>
                        </Route>
                    </Route>
                    <Route path="*" element={<NotFoundPage />} />
                </Route>
                <Route element={<ReaderLayout />}>
                    <Route path="/stories/:workId/chapters/:chapterNumber" element={<ReaderPage />} />
                </Route>
            </Routes>
        </SiteGate>
    );
}

export default function App() {
    return (
        <BrowserRouter>
            <AppRoutes />
        </BrowserRouter>
    );
}
