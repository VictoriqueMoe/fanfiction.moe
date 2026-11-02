import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, type RenderOptions, type RenderResult } from "@testing-library/react";
import type { ReactElement, ReactNode } from "react";
import { MemoryRouter, Route, Routes } from "react-router";
import { AuthContext, type AuthContextValue } from "../context/authContextValue";
import { SiteInfoContext, type SiteInfoContextValue } from "../context/siteInfoContextValue";
import { ThemeContext, type ThemeContextValue } from "../context/themeContextValue";
import type { SiteInfo } from "../types/api";
import type { SessionUser } from "../types/app";
import { makeAuthContext, makeSiteInfo, makeSiteInfoContext, makeThemeContext } from "./fixtures";

export type ProviderOptions = {
    siteInfo?: Partial<SiteInfo>;
    siteInfoContext?: Partial<SiteInfoContextValue>;
    theme?: Partial<ThemeContextValue>;
    user?: SessionUser | null;
    auth?: Partial<AuthContextValue>;
    queryClient?: QueryClient;
    route?: string;
    routeState?: unknown;
    path?: string;
};

export type RenderWithProvidersResult = RenderResult & {
    queryClient: QueryClient;
};

export function createTestQueryClient(): QueryClient {
    return new QueryClient({
        defaultOptions: {
            queries: { retry: false, gcTime: 0, staleTime: 0, refetchOnWindowFocus: false },
            mutations: { retry: false },
        },
    });
}

function wrap(children: ReactNode, options: ProviderOptions, queryClient: QueryClient): ReactElement {
    const siteInfo = makeSiteInfoContext({ siteInfo: makeSiteInfo(options.siteInfo), ...options.siteInfoContext });
    const theme = makeThemeContext(options.theme);
    const auth = makeAuthContext({ user: options.user ?? null, ...options.auth });

    const route = options.route ?? "/";
    const entry = options.routeState === undefined ? route : { pathname: route, state: options.routeState };

    const routed = options.path ? (
        <Routes>
            <Route path={options.path} element={children} />
        </Routes>
    ) : (
        children
    );

    return (
        <QueryClientProvider client={queryClient}>
            <MemoryRouter initialEntries={[entry]}>
                <SiteInfoContext.Provider value={siteInfo}>
                    <AuthContext.Provider value={auth}>
                        <ThemeContext.Provider value={theme}>{routed}</ThemeContext.Provider>
                    </AuthContext.Provider>
                </SiteInfoContext.Provider>
            </MemoryRouter>
        </QueryClientProvider>
    );
}

export function renderWithProviders(
    ui: ReactElement,
    options: ProviderOptions = {},
    renderOptions: Omit<RenderOptions, "wrapper"> = {},
): RenderWithProvidersResult {
    const queryClient = options.queryClient ?? createTestQueryClient();
    const result = render(wrap(ui, options, queryClient), renderOptions);

    return {
        ...result,
        queryClient,
        rerender: (next: ReactNode) => result.rerender(wrap(next, options, queryClient)),
    };
}

export function providerWrapper(
    options: ProviderOptions = {},
): ({ children }: { children: ReactNode }) => ReactElement {
    const queryClient = options.queryClient ?? createTestQueryClient();

    return ({ children }: { children: ReactNode }) => wrap(children, options, queryClient);
}
