import "./api/globalErrorHandlers";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import App from "./App";
import { queryClient } from "./api/queryClient";
import { reportClientError } from "./api/telemetry";
import { RootErrorBoundary } from "./components/RootErrorBoundary/RootErrorBoundary";
import { SiteInfoProvider } from "./context/SiteInfoContext";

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
                    <App />
                </SiteInfoProvider>
            </QueryClientProvider>
        </RootErrorBoundary>
    </StrictMode>,
);
