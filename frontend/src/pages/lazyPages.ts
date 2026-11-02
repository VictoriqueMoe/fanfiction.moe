import { type ComponentType, lazy } from "react";

function named<K extends string>(loader: () => Promise<Record<K, ComponentType>>, name: K) {
    return lazy(() => loader().then(module => ({ default: module[name] })));
}

export const HomePage = named(() => import("./home/HomePage"), "HomePage");
export const BrowsePage = named(() => import("./browse/BrowsePage"), "BrowsePage");
export const MediaTypePage = named(() => import("./browse/MediaTypePage"), "MediaTypePage");
export const CategoryPage = named(() => import("./category/CategoryPage"), "CategoryPage");
export const SearchPage = named(() => import("./search/SearchPage"), "SearchPage");
export const UniversePage = named(() => import("./universe/UniversePage"), "UniversePage");
export const UniverseOverview = named(() => import("./universe/UniversePage"), "UniverseOverview");
export const UniverseCharacters = named(() => import("./universe/UniversePage"), "UniverseCharacters");
export const UniverseWorks = named(() => import("./universe/UniversePage"), "UniverseWorks");
export const UniverseCreatePage = named(() => import("./universe/UniverseCreatePage"), "UniverseCreatePage");
export const CharacterPage = named(() => import("./character/CharacterPage"), "CharacterPage");
export const ChapterLinkPage = named(() => import("./work/ChapterLinkPage"), "ChapterLinkPage");
export const StoryPage = named(() => import("./work/StoryPage"), "StoryPage");
export const ReaderPage = named(() => import("./work/ReaderPage"), "ReaderPage");
export const PostWorkPage = named(() => import("./postwork/PostWorkPage"), "PostWorkPage");
export const ChapterEditorPage = named(() => import("./postwork/ChapterEditorPage"), "ChapterEditorPage");
export const LoginPage = named(() => import("./auth/LoginPage"), "LoginPage");
export const RegisterPage = named(() => import("./auth/RegisterPage"), "RegisterPage");
export const TwoFactorPage = named(() => import("./auth/TwoFactorPage"), "TwoFactorPage");
export const ForgotPasswordPage = named(() => import("./auth/ForgotPasswordPage"), "ForgotPasswordPage");
export const ResetPasswordPage = named(() => import("./auth/ResetPasswordPage"), "ResetPasswordPage");
export const VerifyEmailPage = named(() => import("./auth/VerifyEmailPage"), "VerifyEmailPage");
export const AccountPage = named(() => import("./account/AccountPage"), "AccountPage");
export const NotificationsPage = named(() => import("./notifications/NotificationsPage"), "NotificationsPage");
export const AdminLayout = named(() => import("./admin/AdminLayout"), "AdminLayout");
export const AdminUsersPage = named(() => import("./admin/AdminUsersPage"), "AdminUsersPage");
export const AdminUserPage = named(() => import("./admin/AdminUserPage"), "AdminUserPage");
export const AdminAuditLogPage = named(() => import("./admin/AdminAuditLogPage"), "AdminAuditLogPage");
export const AdminInvitesPage = named(() => import("./admin/AdminInvitesPage"), "AdminInvitesPage");
export const AdminRolesPage = named(() => import("./admin/AdminRolesPage"), "AdminRolesPage");
export const AdminGenresPage = named(() => import("./admin/AdminGenresPage"), "AdminGenresPage");
export const AdminSettingsPage = named(() => import("./admin/AdminSettingsPage"), "AdminSettingsPage");
export const NotFoundPage = named(() => import("./notfound/NotFoundPage"), "NotFoundPage");
