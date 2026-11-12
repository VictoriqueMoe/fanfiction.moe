import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { UploadProgressBar } from "./UploadProgressBar";

describe("UploadProgressBar", () => {
    it("shows how far an upload has got", () => {
        // when
        render(<UploadProgressBar percent={42} />);

        // then
        const bar = screen.getByRole("progressbar", { name: "Upload progress" });
        expect(bar).toHaveAttribute("aria-valuenow", "42");
        expect(bar).toHaveAttribute("aria-valuetext", "Uploading 42%");
        expect(screen.getByText("Uploading 42%")).toBeInTheDocument();
    });

    it("shows the server is processing once every byte is sent", () => {
        // when
        render(<UploadProgressBar percent={100} />);

        // then
        const bar = screen.getByRole("progressbar", { name: "Upload progress" });
        expect(bar).not.toHaveAttribute("aria-valuenow");
        expect(bar).toHaveAttribute("aria-valuetext", "Processing the file…");
        expect(screen.getByText("Processing the file…")).toBeInTheDocument();
    });
});
