import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { providerWrapper } from "../test-utils/render";
import { useConversationView } from "./useConversationView";

const read = vi.hoisted(() => ({ mutate: vi.fn() }));

vi.mock("./mutations/chat", async importOriginal => ({
    ...(await importOriginal<typeof import("./mutations/chat")>()),
    useMarkChatRoomRead: () => read,
}));

vi.mock("../api/realtime/socket", () => ({ sendRaw: vi.fn(), onStatus: () => () => undefined }));

beforeEach(() => {
    read.mutate.mockReset();
});

describe("useConversationView", () => {
    it("does not mark a thread read when nothing in it is unread", () => {
        // when
        renderHook(() => useConversationView("room-1", "m1", false), { wrapper: providerWrapper() });

        // then
        expect(read.mutate).not.toHaveBeenCalled();
    });

    it("marks an unread thread read once its messages are there", () => {
        // given
        const { rerender } = renderHook(
            ({ latest }: { latest: string | undefined }) => useConversationView("room-1", latest, true),
            { wrapper: providerWrapper(), initialProps: { latest: undefined as string | undefined } },
        );
        expect(read.mutate).not.toHaveBeenCalled();

        // when
        rerender({ latest: "m1" });

        // then
        expect(read.mutate).toHaveBeenCalledExactlyOnceWith("room-1");
    });
});
