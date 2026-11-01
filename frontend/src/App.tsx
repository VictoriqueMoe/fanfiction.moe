import { BrowserRouter, Navigate, Route, Routes } from "react-router";
import { AppLayout } from "./components/layout/AppLayout/AppLayout";
import { SiteGate } from "./components/SiteGate/SiteGate";
import {
    BrowsePage,
    CategoryPage,
    CharacterPage,
    HomePage,
    LoginPage,
    MediaTypePage,
    NotFoundPage,
    PostWorkPage,
    RegisterPage,
    SearchPage,
    TwoFactorPage,
    UniverseCharacters,
    UniverseCreatePage,
    UniverseLore,
    UniverseOverview,
    UniversePage,
    UniverseWorks,
    WorkPage,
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
                    <Route path="/universes/new" element={<UniverseCreatePage />} />
                    <Route path="/universes/:universeId" element={<UniversePage />}>
                        <Route index element={<UniverseOverview />} />
                        <Route path="lore" element={<UniverseLore />} />
                        <Route path="characters" element={<UniverseCharacters />} />
                        <Route path="stories" element={<UniverseWorks />} />
                    </Route>
                    <Route path="/characters/:characterId" element={<CharacterPage />} />
                    <Route path="/search" element={<SearchPage />} />
                    <Route path="/stories" element={<Navigate to="/browse" replace />} />
                    <Route path="/stories/new" element={<PostWorkPage />} />
                    <Route path="/stories/:workId" element={<WorkPage />} />
                    <Route path="/stories/:workId/chapters/:chapterNumber" element={<WorkPage />} />
                    <Route path="/login" element={<LoginPage />} />
                    <Route path="/login/verify" element={<TwoFactorPage />} />
                    <Route path="/register" element={<RegisterPage />} />
                    <Route path="*" element={<NotFoundPage />} />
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
