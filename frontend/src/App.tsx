import { BrowserRouter, Navigate, Route, Routes } from "react-router";
import { AppLayout } from "./components/layout/AppLayout/AppLayout";
import { ReaderLayout } from "./components/layout/ReaderLayout/ReaderLayout";
import { ProtectedRoute } from "./components/ProtectedRoute/ProtectedRoute";
import { EditableRoute } from "./pages/guards/EditableRoute";
import { SiteGate } from "./components/SiteGate/SiteGate";
import {
    AccountData,
    AccountPage,
    AccountProfile,
    AccountSignIn,
    AdminAnnouncementsPage,
    AdminAuditLogPage,
    AdminBannedGifsPage,
    AdminGenresPage,
    AdminInvitesPage,
    AdminLayout,
    AdminMoveStoriesPage,
    AdminRolesPage,
    AdminSettingsPage,
    AdminUserPage,
    AdminUsersPage,
    AdminReportsPage,
    AdminWranglingPage,
    AnnouncementPage,
    AnnouncementsPage,
    AppPage,
    BrowsePage,
    CategoryCastPage,
    CategoryPage,
    ChapterEditorPage,
    ChapterLinkPage,
    CharacterEditPage,
    CharacterPage,
    ConversationPage,
    LetterToPage,
    MessagesIndex,
    MessagesLayout,
    NewLetterPage,
    ForgotPasswordPage,
    HomePage,
    ImportPage,
    LoginPage,
    LoreEditor,
    LoreLinkPage,
    LorePageView,
    MediaTypePage,
    NotFoundPage,
    NotificationsPage,
    OtherStoriesPage,
    PostWorkPage,
    RegisterPage,
    ResetPasswordPage,
    SearchPage,
    LegalPage,
    ProfileBookmarks,
    ProfileIndex,
    ProfilePage,
    ProfileSeries,
    ProfileStories,
    ProfileUniverses,
    SeriesPage,
    ShelfBookmarksPage,
    ShelfFollowingPage,
    ShelfLayout,
    ShelfReadingPage,
    ShelfSeriesPage,
    TwoFactorPage,
    UniverseCharacters,
    UniverseCreatePage,
    UniverseLore,
    UniverseOverview,
    UniversePage,
    UniverseSettings,
    UniversesPage,
    UniverseWorks,
    ReaderPage,
    StoryPage,
    SuggestionPage,
    SuggestionsPage,
    VerifyEmailPage,
} from "./pages/lazyPages";

export function AppRoutes() {
    return (
        <SiteGate>
            <Routes>
                <Route element={<AppLayout />}>
                    <Route path="/" element={<HomePage />} />
                    <Route path="/browse" element={<BrowsePage />} />
                    <Route path="/browse/universes" element={<UniversesPage />} />
                    <Route path="/browse/no-fandom" element={<OtherStoriesPage />} />
                    <Route path="/browse/:mediaType" element={<MediaTypePage />} />
                    <Route path="/categories/:categoryId" element={<CategoryPage />} />
                    <Route path="/categories/:categoryId/characters" element={<CategoryCastPage />} />
                    <Route path="/universes/:universeId" element={<UniversePage />}>
                        <Route index element={<UniverseOverview />} />
                        <Route path="lore" element={<UniverseLore />} />
                        <Route path="lore/:pageId" element={<LorePageView />} />
                        <Route element={<ProtectedRoute />}>
                            <Route element={<EditableRoute resource="universe" />}>
                                <Route path="lore/new" element={<LoreEditor />} />
                                <Route path="lore/:pageId/edit" element={<LoreEditor />} />
                                <Route path="settings" element={<UniverseSettings />} />
                            </Route>
                        </Route>
                        <Route path="characters" element={<UniverseCharacters />} />
                        <Route path="stories" element={<UniverseWorks />} />
                    </Route>
                    <Route path="/lore/:pageId" element={<LoreLinkPage />} />
                    <Route path="/characters/:characterId" element={<CharacterPage />} />
                    <Route path="/chapters/:chapterId" element={<ChapterLinkPage />} />
                    <Route path="/search" element={<SearchPage />} />
                    <Route path="/series/:seriesId" element={<SeriesPage />} />
                    <Route path="/announcements" element={<AnnouncementsPage />} />
                    <Route path="/announcements/:id" element={<AnnouncementPage />} />
                    <Route path="/suggestions" element={<SuggestionsPage />} />
                    <Route path="/suggestions/:id" element={<SuggestionPage />} />
                    <Route path="/app" element={<AppPage />} />
                    <Route path="/about" element={<LegalPage />} />
                    <Route path="/help" element={<LegalPage />} />
                    <Route path="/terms" element={<LegalPage />} />
                    <Route path="/privacy" element={<LegalPage />} />
                    <Route path="/content-policy" element={<LegalPage />} />
                    <Route path="/users/:username" element={<ProfilePage />}>
                        <Route index element={<ProfileIndex />} />
                        <Route path="stories" element={<ProfileStories />} />
                        <Route path="series" element={<ProfileSeries />} />
                        <Route path="bookmarks" element={<ProfileBookmarks />} />
                        <Route path="universes" element={<ProfileUniverses />} />
                    </Route>
                    <Route path="/stories" element={<Navigate to="/browse" replace />} />
                    <Route element={<ProtectedRoute />}>
                        <Route path="/stories/new" element={<PostWorkPage />} />
                        <Route path="/stories/import" element={<ImportPage />} />
                        <Route path="/universes/new" element={<UniverseCreatePage />} />
                        <Route element={<EditableRoute resource="storyChapters" />}>
                            <Route path="/stories/:workId/chapters/new" element={<ChapterEditorPage />} />
                        </Route>
                        <Route element={<EditableRoute resource="story" />}>
                            <Route path="/stories/:workId/edit" element={<PostWorkPage />} />
                            <Route
                                path="/stories/:workId/chapters/:chapterNumber/edit"
                                element={<ChapterEditorPage />}
                            />
                        </Route>
                        <Route element={<EditableRoute resource="character" />}>
                            <Route path="/characters/:characterId/edit" element={<CharacterEditPage />} />
                        </Route>
                    </Route>
                    <Route path="/stories/:workId" element={<StoryPage />} />
                    <Route path="/login" element={<LoginPage />} />
                    <Route path="/login/verify" element={<TwoFactorPage />} />
                    <Route path="/register" element={<RegisterPage />} />
                    <Route path="/forgot-password" element={<ForgotPasswordPage />} />
                    <Route path="/reset-password" element={<ResetPasswordPage />} />
                    <Route path="/verify-email" element={<VerifyEmailPage />} />
                    <Route element={<ProtectedRoute />}>
                        <Route path="/account" element={<AccountPage />}>
                            <Route index element={<AccountProfile />} />
                            <Route path="sign-in" element={<AccountSignIn />} />
                            <Route path="data" element={<AccountData />} />
                        </Route>
                        <Route path="/notifications" element={<NotificationsPage />} />
                        <Route path="/messages" element={<MessagesLayout />}>
                            <Route index element={<MessagesIndex />} />
                            <Route path="new" element={<NewLetterPage />} />
                            <Route path="to/:userId" element={<LetterToPage />} />
                            <Route path=":roomId" element={<ConversationPage />} />
                        </Route>
                        <Route path="/shelf" element={<ShelfLayout />}>
                            <Route index element={<ShelfBookmarksPage />} />
                            <Route path="reading" element={<ShelfReadingPage key="in-progress" />} />
                            <Route path="finished" element={<ShelfReadingPage key="finished" />} />
                            <Route path="following" element={<ShelfFollowingPage />} />
                            <Route path="series" element={<ShelfSeriesPage />} />
                        </Route>
                    </Route>
                    <Route element={<ProtectedRoute permission="view_admin_panel" />}>
                        <Route path="/admin" element={<AdminLayout />}>
                            <Route element={<ProtectedRoute permission="view_users" />}>
                                <Route path="users" element={<AdminUsersPage />} />
                                <Route path="users/:userId" element={<AdminUserPage />} />
                            </Route>
                            <Route element={<ProtectedRoute permission="manage_reports" />}>
                                <Route path="reports" element={<AdminReportsPage />} />
                            </Route>
                            <Route element={<ProtectedRoute permission="wrangle_categories" />}>
                                <Route path="wrangling" element={<AdminWranglingPage />} />
                                <Route path="wrangling/fandoms/:categoryId/move" element={<AdminMoveStoriesPage />} />
                            </Route>
                            <Route element={<ProtectedRoute permission="view_audit_log" />}>
                                <Route path="audit-log" element={<AdminAuditLogPage />} />
                            </Route>
                            <Route element={<ProtectedRoute permission="manage_roles" />}>
                                <Route path="invites" element={<AdminInvitesPage />} />
                                <Route path="roles" element={<AdminRolesPage />} />
                            </Route>
                            <Route element={<ProtectedRoute permission="manage_settings" />}>
                                <Route path="announcements" element={<AdminAnnouncementsPage />} />
                                <Route path="genres" element={<AdminGenresPage />} />
                                <Route path="banned-gifs" element={<AdminBannedGifsPage />} />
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
