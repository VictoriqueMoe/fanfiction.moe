import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeAnnouncement, makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { AdminAnnouncementsPage } from "./AdminAnnouncementsPage";

const queries = vi.hoisted(() => ({ useAnnouncements: vi.fn() }));
const mutations = vi.hoisted(() => ({
    useCreateAnnouncement: vi.fn(),
    useUpdateAnnouncement: vi.fn(),
    usePinAnnouncement: vi.fn(),
    useDeleteAnnouncement: vi.fn(),
}));

vi.mock("../../hooks/queries/announcements", () => queries);
vi.mock("../../hooks/mutations/announcements", () => mutations);

function mutation() {
    return { mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null };
}

const announcement = makeAnnouncement({ id: "a1", title: "Doors open" });

function renderPage() {
    return renderWithProviders(<AdminAnnouncementsPage />, {
        user: makeSessionUser(),
        auth: { permissions: ["manage_settings"] },
    });
}

beforeEach(() => {
    queries.useAnnouncements.mockReturnValue({
        announcements: { announcements: [announcement], total: 1, limit: 20, offset: 0 },
        loading: false,
        error: null,
    });
    for (const hook of Object.values(mutations)) {
        hook.mockReturnValue(mutation());
    }
});

describe("AdminAnnouncementsPage", () => {
    it("publishes a new announcement with a tidied title", async () => {
        // given
        const user = userEvent.setup();
        const create = mutation();
        mutations.useCreateAnnouncement.mockReturnValue(create);
        renderPage();

        // when
        await user.click(screen.getByRole("button", { name: "Write an announcement" }));
        await user.type(screen.getByRole("textbox", { name: "Title" }), "  New shelves ");
        await user.type(screen.getByRole("textbox", { name: "Announcement" }), "Come and **see**.");
        await user.click(screen.getByRole("button", { name: "Publish" }));

        // then
        expect(create.mutate).toHaveBeenCalledWith(
            { title: "New shelves", body: "Come and **see**." },
            expect.objectContaining({ onSuccess: expect.any(Function) }),
        );
    });

    it("previews the markdown as it will be shown", async () => {
        // given
        const user = userEvent.setup();
        renderPage();
        await user.click(screen.getByRole("button", { name: "Write an announcement" }));
        await user.type(screen.getByRole("textbox", { name: "Announcement" }), "## Big news\n\nCome and **see**.");

        // when
        await user.click(screen.getByRole("button", { name: "Preview" }));

        // then
        const preview = screen.getByRole("region", { name: "Preview" });
        expect(within(preview).getByRole("heading", { name: "Big news" })).toBeInTheDocument();
        expect(within(preview).getByText("see").tagName).toBe("STRONG");

        // when
        await user.click(screen.getByRole("button", { name: "Write" }));

        // then what was written is still there
        expect(screen.getByRole("textbox", { name: "Announcement" })).toHaveValue("## Big news\n\nCome and **see**.");
    });

    it("refuses to publish without a title", async () => {
        // given
        const user = userEvent.setup();
        renderPage();

        // when
        await user.click(screen.getByRole("button", { name: "Write an announcement" }));

        // then
        expect(screen.getByRole("button", { name: "Publish" })).toBeDisabled();
    });

    it("opens an announcement for editing with what it already says", async () => {
        // given
        const user = userEvent.setup();
        const update = mutation();
        mutations.useUpdateAnnouncement.mockReturnValue(update);
        renderPage();

        // when
        await user.click(screen.getByRole("button", { name: "Edit" }));
        await user.click(screen.getByRole("button", { name: "Save the changes" }));

        // then
        expect(screen.getByRole("textbox", { name: "Title" })).toHaveValue("Doors open");
        expect(update.mutate).toHaveBeenCalledWith(
            { id: "a1", input: { title: "Doors open", body: announcement.body } },
            expect.objectContaining({ onSuccess: expect.any(Function) }),
        );
    });

    it("pins an announcement", async () => {
        // given
        const user = userEvent.setup();
        const pin = mutation();
        mutations.usePinAnnouncement.mockReturnValue(pin);
        renderPage();

        // when
        await user.click(screen.getByRole("button", { name: "Pin" }));

        // then
        expect(pin.mutate).toHaveBeenCalledWith({ id: "a1", pinned: true });
    });

    it("asks before deleting and deletes only once confirmed", async () => {
        // given
        const user = userEvent.setup();
        const remove = mutation();
        mutations.useDeleteAnnouncement.mockReturnValue(remove);
        renderPage();

        // when
        await user.click(screen.getByRole("button", { name: "Delete" }));
        const dialog = screen.getByRole("dialog", { name: "Delete this announcement?" });

        // then
        expect(remove.mutate).not.toHaveBeenCalled();

        // when
        await user.click(within(dialog).getByRole("button", { name: "Delete it and its comments" }));

        // then
        expect(remove.mutate).toHaveBeenCalledWith("a1", expect.objectContaining({ onSuccess: expect.any(Function) }));
    });
});
