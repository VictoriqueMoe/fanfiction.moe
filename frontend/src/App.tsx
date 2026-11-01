import { Suspense } from "react";
import { BrowserRouter, Route, Routes } from "react-router";
import { SiteGate } from "./components/SiteGate/SiteGate";
import { HomePage, NotFoundPage } from "./pages/lazyPages";

export function AppRoutes() {
    return (
        <SiteGate>
            <Suspense fallback={<p role="status">Loading…</p>}>
                <Routes>
                    <Route path="/" element={<HomePage />} />
                    <Route path="*" element={<NotFoundPage />} />
                </Routes>
            </Suspense>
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
