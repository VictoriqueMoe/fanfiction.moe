import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useDebouncedValue } from "./useDebouncedValue";

beforeEach(() => {
    vi.useFakeTimers();
});

afterEach(() => {
    vi.useRealTimers();
});

describe("useDebouncedValue", () => {
    it("keeps the old value until typing pauses for the whole delay", () => {
        // given
        const { result, rerender } = renderHook(({ text }) => useDebouncedValue(text, 200), {
            initialProps: { text: "g" },
        });

        // when
        rerender({ text: "go" });
        act(() => {
            vi.advanceTimersByTime(150);
        });
        rerender({ text: "gos" });
        act(() => {
            vi.advanceTimersByTime(150);
        });

        // then
        expect(result.current).toBe("g");
    });

    it("hands over the latest value once typing has paused", () => {
        // given
        const { result, rerender } = renderHook(({ text }) => useDebouncedValue(text, 200), {
            initialProps: { text: "g" },
        });

        // when
        rerender({ text: "gos" });
        act(() => {
            vi.advanceTimersByTime(200);
        });

        // then
        expect(result.current).toBe("gos");
    });
});
