import "./api/globalErrorHandlers";
import "@fontsource/short-stack/400.css";
import "@fontsource/darumadrop-one/400.css";
import "@fontsource/yomogi/400.css";
import "@fontsource-variable/literata/wght.css";
import "@fontsource-variable/literata/wght-italic.css";
import "@fontsource/atkinson-hyperlegible/400.css";
import "@fontsource/atkinson-hyperlegible/700.css";
import "@fontsource/lexend/400.css";
import "@fontsource/lexend/700.css";
import "./styles/variables.css";
import "./styles/global.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import App from "./App";
import { queryClient } from "./api/queryClient";
import { setReaderLanguages } from "./api/readerLanguages";
import { reportClientError } from "./api/telemetry";
import { RootErrorBoundary } from "./components/RootErrorBoundary/RootErrorBoundary";
import { AuthProvider } from "./context/AuthContext";
import { SiteInfoProvider } from "./context/SiteInfoContext";
import { ThemeProvider } from "./context/ThemeContext";
import { storyLanguagesFrom } from "./domain/works";
import { setPlatformErrorReporter } from "./platform/errorReporter";
import { loadSiteFonts } from "./platform/fonts";
import { watchInstallPrompt } from "./platform/installPrompt";
import { LocalStorage, STORAGE_KEYS } from "./platform/localStore";

setPlatformErrorReporter(reportClientError);
setReaderLanguages(storyLanguagesFrom(LocalStorage.getString(STORAGE_KEYS.STORY_LANGUAGES)));
loadSiteFonts();
watchInstallPrompt();

const container = document.getElementById("root");

if (container === null) {
    throw new Error("index.html has no #root element");
}

createRoot(container, {
    onUncaughtError: (error, errorInfo) => {
        reportClientError(error, { source: "uncaught", componentStack: errorInfo.componentStack });
    },
    onCaughtError: (error, errorInfo) => {
        reportClientError(error, { source: "caught", componentStack: errorInfo.componentStack });
    },
    onRecoverableError: (error, errorInfo) => {
        reportClientError(error, { source: "recoverable", componentStack: errorInfo.componentStack });
    },
}).render(
    <StrictMode>
        <RootErrorBoundary>
            <QueryClientProvider client={queryClient}>
                <SiteInfoProvider>
                    <AuthProvider>
                        <ThemeProvider>
                            <App />
                        </ThemeProvider>
                    </AuthProvider>
                </SiteInfoProvider>
            </QueryClientProvider>
        </RootErrorBoundary>
    </StrictMode>,
);
