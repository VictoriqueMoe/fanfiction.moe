import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, onTestFinished, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { WorkComment } from "../../types/api";
import { CommentsSection } from "./CommentsSection";

const queries = vi.hoisted(() => ({ useWorkComments: vi.fn() }));
const mutations = vi.hoisted(() => ({
    edit: { mutate: vi.fn(), isPending: false, error: null },
    remove: { mutate: vi.fn(), isPending: false, error: null },
    like: { mutate: vi.fn(), isPending: false, error: null },
}));

vi.mock("../../hooks/queries/works", () => ({ useWorkComments: queries.useWorkComments, COMMENTS_PAGE_SIZE: 20 }));
vi.mock("../../hooks/mutations/works", () => ({
    useEditComment: () => mutations.edit,
    useDeleteComment: () => mutations.remove,
    useLikeComment: () => mutations.like,
    useUnlikeComment: () => mutations.like,
}));
vi.mock("../CommentComposer/CommentComposer", () => ({ CommentComposer: () => null }));

const comment: WorkComment = {
    id: "c-1",
    author: { id: "u-1", username: "kazuya", display_name: "Kazuya" },
    body: "Seconded!",
    media: [],
    like_count: 0,
    user_liked: false,
    liked_by: [],
    is_author: false,
    created_at: "2026-11-10T09:00:00Z",
};
const target = { kind: "suggestion", id: "sg-1" } as const;

beforeEach(() => {
    queries.useWorkComments.mockReturnValue({
        comments: { comments: [comment], total: 1, limit: 20, offset: 0 },
        loading: false,
        error: null,
    });
});

describe("CommentsSection", () => {
    it("lets the comment's author edit it", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<CommentsSection target={target} blocked={false} />, {
            user: makeSessionUser({ id: "u-1" }),
        });

        // when
        await user.click(screen.getByRole("button", { name: "Edit" }));
        const box = screen.getByLabelText("Edit the comment");
        await user.clear(box);
        await user.type(box, " Seconded, twice! ");
        await user.click(screen.getByRole("button", { name: "Save" }));

        // then
        expect(mutations.edit.mutate).toHaveBeenCalledWith(
            { target, commentId: "c-1", body: "Seconded, twice!" },
            expect.anything(),
        );
    });

    it("lets staff who may edit any comment edit someone else's", () => {
        // when
        renderWithProviders(<CommentsSection target={target} blocked={false} />, {
            user: makeSessionUser({ id: "staff" }),
            auth: { permissions: ["edit_any_comment"] },
        });

        // then
        expect(screen.getByRole("button", { name: "Edit" })).toBeInTheDocument();
    });

    it("lets you like your own comment", async () => {
        // given
        const user = userEvent.setup();
        const viewer = makeSessionUser({ id: "u-1" });
        renderWithProviders(<CommentsSection target={target} blocked={false} />, { user: viewer });

        // when
        await user.click(screen.getByRole("button", { name: "Like" }));

        // then
        expect(mutations.like.mutate).toHaveBeenCalledWith({ target, commentId: "c-1", liker: viewer });
    });

    it("scrolls to a linked comment once, not again each time the comments change", () => {
        // given a page opened from a link to the comment
        const scrolls = vi.fn();
        const original = Element.prototype.scrollIntoView;
        Element.prototype.scrollIntoView = scrolls;
        onTestFinished(() => {
            Element.prototype.scrollIntoView = original;
        });
        const { rerender } = renderWithProviders(<CommentsSection target={target} blocked={false} />, {
            route: "/#comment-c-1",
        });

        // when the comments change, as after a reply
        queries.useWorkComments.mockReturnValue({
            comments: { comments: [{ ...comment, like_count: 1 }], total: 1, limit: 20, offset: 0 },
            loading: false,
            error: null,
        });
        rerender(<CommentsSection target={target} blocked={false} />);

        // then
        expect(scrolls).toHaveBeenCalledTimes(1);
    });

    it("shows anyone who liked a comment", async () => {
        // given
        const user = userEvent.setup();
        queries.useWorkComments.mockReturnValue({
            comments: {
                comments: [
                    {
                        ...comment,
                        like_count: 2,
                        liked_by: [
                            { id: "u-2", username: "ange", display_name: "Ange" },
                            { id: "u-3", username: "battler", display_name: "Battler" },
                        ],
                    },
                ],
                total: 1,
                limit: 20,
                offset: 0,
            },
            loading: false,
            error: null,
        });
        renderWithProviders(<CommentsSection target={target} blocked={false} />);

        // when
        await user.click(screen.getByRole("button", { name: "2 likes" }));

        // then
        const dialog = screen.getByRole("dialog", { name: "Liked by" });
        expect(within(dialog).getByRole("link", { name: "Ange" })).toHaveAttribute("href", "/users/ange");
        expect(within(dialog).getByRole("link", { name: "Battler" })).toBeInTheDocument();
    });

    it("shows no like count on a comment nobody has liked", () => {
        // when
        renderWithProviders(<CommentsSection target={target} blocked={false} />);

        // then
        expect(screen.queryByRole("button", { name: /likes?$/ })).not.toBeInTheDocument();
    });

    it("offers no edit on another member's comment", () => {
        // when
        renderWithProviders(<CommentsSection target={target} blocked={false} />, {
            user: makeSessionUser({ id: "someone-else" }),
        });

        // then
        expect(screen.queryByRole("button", { name: "Edit" })).not.toBeInTheDocument();
    });
});
