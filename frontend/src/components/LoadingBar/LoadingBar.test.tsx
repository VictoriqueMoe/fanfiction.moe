import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { LoadingBar } from "./LoadingBar";

describe("LoadingBar", () => {
    it("announces loading while active", () => {
        // when
        render(<LoadingBar active />);

        // then
        expect(screen.getByRole("progressbar", { name: "Loading" })).toHaveAttribute("data-active", "true");
    });

    it("is hidden from assistive technology while idle", () => {
        // when
        render(<LoadingBar active={false} />);

        // then
        expect(screen.queryByRole("progressbar")).toBeNull();
    });
});
