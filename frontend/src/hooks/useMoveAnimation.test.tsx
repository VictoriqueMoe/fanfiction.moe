import { render, screen } from "@testing-library/react";
import { useRef } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { type MoveAnimation, useMoveAnimation } from "./useMoveAnimation";

const animate = vi.fn<(keyframes: Keyframe[], options: KeyframeAnimationOptions) => void>();

type ShelfProps = {
    order: string[];
    busy?: boolean;
    onReady: (motion: MoveAnimation<HTMLLIElement>) => void;
};

function Shelf({ order, busy = false, onReady }: ShelfProps) {
    const away = useRef<HTMLParagraphElement>(null);
    const motion = useMoveAnimation<HTMLLIElement>(order, busy, away);
    onReady(motion);

    return (
        <div>
            <p ref={away} tabIndex={-1}>
                moved
            </p>
            <ol>
                {order.map((key, index) => (
                    <li key={key} ref={motion.track(key)} data-top={index * 100}>
                        <button type="button">{`${key} summary`}</button>
                        <div>
                            <button type="button" disabled={index === 0}>
                                {`${key} earlier`}
                            </button>
                            <button type="button">{`${key} later`}</button>
                        </div>
                    </li>
                ))}
            </ol>
        </div>
    );
}

beforeEach(() => {
    animate.mockReset();
    vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (this: HTMLElement) {
        return new DOMRect(0, Number(this.dataset.top ?? 0), 100, 100);
    });
    Object.defineProperty(HTMLElement.prototype, "animate", { configurable: true, writable: true, value: animate });
});

afterEach(() => {
    vi.restoreAllMocks();
});

describe("useMoveAnimation", () => {
    it("slides each moved item from where it was and gives focus back to the button pressed", () => {
        // given
        let motion: MoveAnimation<HTMLLIElement> | undefined;
        const { rerender } = render(
            <Shelf
                order={["a", "b"]}
                onReady={ready => {
                    motion = ready;
                }}
            />,
        );
        screen.getByRole("button", { name: "b later" }).focus();
        motion?.remember("b");

        // when
        rerender(
            <Shelf
                order={["b", "a"]}
                onReady={ready => {
                    motion = ready;
                }}
            />,
        );

        // then
        const slides = animate.mock.calls.map(([keyframes]) => keyframes[0].transform);
        expect(slides).toContain("translate(0px, 100px)");
        expect(slides).toContain("translate(0px, -100px)");
        expect(screen.getByRole("button", { name: "b later" })).toHaveFocus();
    });

    it("waits for the save to finish before giving focus back", () => {
        // given
        let motion: MoveAnimation<HTMLLIElement> | undefined;
        const ready = (next: MoveAnimation<HTMLLIElement>) => {
            motion = next;
        };
        const { rerender } = render(<Shelf order={["a", "b"]} onReady={ready} />);
        screen.getByRole("button", { name: "b later" }).focus();
        motion?.remember("b");
        screen.getByRole("button", { name: "b later" }).blur();

        // when
        rerender(<Shelf order={["b", "a"]} busy onReady={ready} />);
        const whileSaving = document.activeElement;
        rerender(<Shelf order={["b", "a"]} onReady={ready} />);

        // then
        expect(whileSaving).toBe(document.body);
        expect(screen.getByRole("button", { name: "b later" })).toHaveFocus();
    });

    it("gives focus to the story list's status line when the moved item left the page", () => {
        // given
        let motion: MoveAnimation<HTMLLIElement> | undefined;
        const ready = (next: MoveAnimation<HTMLLIElement>) => {
            motion = next;
        };
        const { rerender } = render(<Shelf order={["a", "b"]} onReady={ready} />);
        screen.getByRole("button", { name: "b later" }).focus();
        motion?.remember("b");

        // when
        rerender(<Shelf order={["a"]} onReady={ready} />);

        // then
        expect(screen.getByText("moved")).toHaveFocus();
    });

    it("leaves focus where it is when the person moved on to something else", () => {
        // given
        let motion: MoveAnimation<HTMLLIElement> | undefined;
        const ready = (next: MoveAnimation<HTMLLIElement>) => {
            motion = next;
        };
        const { rerender } = render(<Shelf order={["a", "b"]} onReady={ready} />);
        screen.getByRole("button", { name: "b later" }).focus();
        motion?.remember("b");
        screen.getByRole("button", { name: "a summary" }).focus();

        // when
        rerender(<Shelf order={["b", "a"]} onReady={ready} />);

        // then
        expect(screen.getByRole("button", { name: "a summary" })).toHaveFocus();
    });

    it("gives focus to another button of the moved item when the one pressed is now disabled", () => {
        // given
        let motion: MoveAnimation<HTMLLIElement> | undefined;
        const ready = (next: MoveAnimation<HTMLLIElement>) => {
            motion = next;
        };
        const { rerender } = render(<Shelf order={["a", "b"]} onReady={ready} />);
        screen.getByRole("button", { name: "b earlier" }).focus();
        motion?.remember("b");

        // when
        rerender(<Shelf order={["b", "a"]} onReady={ready} />);

        // then
        expect(screen.getByRole("button", { name: "b earlier" })).toBeDisabled();
        expect(screen.getByRole("button", { name: "b later" })).toHaveFocus();
    });

    it("leaves a dropped item where it was let go and slides only the others", () => {
        // given
        let motion: MoveAnimation<HTMLLIElement> | undefined;
        const { rerender } = render(
            <Shelf
                order={["a", "b"]}
                onReady={ready => {
                    motion = ready;
                }}
            />,
        );
        motion?.remember("b", true);

        // when
        rerender(
            <Shelf
                order={["b", "a"]}
                onReady={ready => {
                    motion = ready;
                }}
            />,
        );

        // then
        const slides = animate.mock.calls.map(([keyframes]) => keyframes[0].transform).filter(Boolean);
        expect(slides).toEqual(["translate(0px, -100px)"]);
    });

    it("does nothing when the order changes without a move", () => {
        // given
        const { rerender } = render(<Shelf order={["a", "b"]} onReady={() => {}} />);

        // when
        rerender(<Shelf order={["b", "a"]} onReady={() => {}} />);

        // then
        expect(animate).not.toHaveBeenCalled();
    });
});
