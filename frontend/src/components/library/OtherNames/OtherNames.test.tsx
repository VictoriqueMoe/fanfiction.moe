import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { OtherNames } from "./OtherNames";

describe("OtherNames", () => {
    it("keeps a long list of names folded away behind its count", () => {
        // when
        render(<OtherNames names={["Umineko no Naku Koro ni", "When They Cry 3", "うみねこのなく頃に"]} />);

        // then
        expect(
            screen.getByRole("button", { name: "Also known as 3 other names", expanded: false }),
        ).toBeInTheDocument();
        expect(screen.queryByText(/When They Cry 3/)).not.toBeVisible();
    });

    it("shows every name once opened", async () => {
        // given
        render(<OtherNames names={["Umineko no Naku Koro ni", "When They Cry 3"]} />);

        // when
        await userEvent.click(screen.getByRole("button", { name: "Also known as 2 other names" }));

        // then
        expect(screen.getByRole("button", { name: "Hide the other names", expanded: true })).toBeInTheDocument();
        expect(screen.getByText("Umineko no Naku Koro ni, When They Cry 3")).toBeVisible();
    });

    it("shows nothing when there are no other names", () => {
        // when
        const { container } = render(<OtherNames names={[]} />);

        // then
        expect(container).toBeEmptyDOMElement();
    });
});
