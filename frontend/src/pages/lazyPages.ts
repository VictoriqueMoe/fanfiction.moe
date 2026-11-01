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
export const UniverseLore = named(() => import("./universe/UniversePage"), "UniverseLore");
export const UniverseCharacters = named(() => import("./universe/UniversePage"), "UniverseCharacters");
export const UniverseWorks = named(() => import("./universe/UniversePage"), "UniverseWorks");
export const UniverseCreatePage = named(() => import("./universe/UniverseCreatePage"), "UniverseCreatePage");
export const CharacterPage = named(() => import("./character/CharacterPage"), "CharacterPage");
export const WorkPage = named(() => import("./work/WorkPage"), "WorkPage");
export const PostWorkPage = named(() => import("./postwork/PostWorkPage"), "PostWorkPage");
export const LoginPage = named(() => import("./auth/LoginPage"), "LoginPage");
export const RegisterPage = named(() => import("./auth/RegisterPage"), "RegisterPage");
export const TwoFactorPage = named(() => import("./auth/TwoFactorPage"), "TwoFactorPage");
export const NotFoundPage = named(() => import("./notfound/NotFoundPage"), "NotFoundPage");
