import { QueryClientProvider } from "@tanstack/react-query";
import { renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it } from "vitest";
import { queryKeys } from "../../api/queryKeys";
import { createTestQueryClient } from "../../test-utils/render";
import { useFirstLoadsSettled } from "./activity";

describe("useFirstLoadsSettled", () => {
    it("waits while a page's first load is on its way and settles once it has arrived", async () => {
        // given a first load still on its way
        const client = createTestQueryClient();
        let arrive: (value: string) => void = () => undefined;
        const loading = client.fetchQuery({
            queryKey: queryKeys.works.detail("grey-wolf"),
            queryFn: () =>
                new Promise<string>(resolve => {
                    arrive = resolve;
                }),
        });
        const wrapper = ({ children }: { children: ReactNode }) => (
            <QueryClientProvider client={client}>{children}</QueryClientProvider>
        );

        // when
        const { result } = renderHook(() => useFirstLoadsSettled("page"), { wrapper });

        // then
        await new Promise(resolve => {
            setTimeout(resolve, 100);
        });
        expect(result.current).toBe(false);

        // when
        arrive("The Grey Wolf");
        await loading;

        // then
        await waitFor(() => {
            expect(result.current).toBe(true);
        });
    });

    it("settles nothing while nothing is being watched", () => {
        // given
        const client = createTestQueryClient();
        const wrapper = ({ children }: { children: ReactNode }) => (
            <QueryClientProvider client={client}>{children}</QueryClientProvider>
        );

        // when
        const { result } = renderHook(() => useFirstLoadsSettled(null), { wrapper });

        // then
        expect(result.current).toBe(false);
    });
});
