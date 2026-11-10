import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import type { Category, MediaType, SearchResult } from "../../types/api";
import { CategoryPicker } from "./CategoryPicker";

const search = vi.hoisted(() => ({ useSiteSearch: vi.fn() }));
const works = vi.hoisted(() => ({ useMyCategories: vi.fn() }));
const link = vi.hoisted(() => ({ mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null }));
const check = vi.hoisted(() => ({ mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null }));

vi.mock("../../hooks/queries/search", () => ({ ...search, SEARCH_DEBOUNCE_MS: 0 }));
vi.mock("../../hooks/queries/works", () => works);
vi.mock("../../hooks/mutations/works", () => {
    const idle = { mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null };

    return {
        useCheckCategory: () => check,
        useFandomForTitle: () => idle,
        useLinkFandom: () => link,
    };
});

const MEDIA_TYPES = [
    { slug: "anime", name: "Anime & Manga" },
    { slug: "games", name: "Games" },
] as unknown as MediaType[];

function found(title: string, exact: boolean): SearchResult {
    return {
        type: "fandom",
        id: "umineko",
        parent_id: "anime",
        parent_title: "Anime & Manga",
        title,
        url: "/categories/umineko",
        author: { username: "", display_name: "" },
        created_at: "2026-11-07T00:00:00Z",
        exact,
    };
}

beforeEach(() => {
    search.useSiteSearch.mockReturnValue({ results: [] });
    works.useMyCategories.mockReturnValue({ categories: [] });
    link.mutate.mockReset();
    check.mutate.mockReset();
});

describe("CategoryPicker", () => {
    it("lists the fandoms and universes the writer has written in when the box is clicked", async () => {
        // given
        const user = userEvent.setup();
        works.useMyCategories.mockReturnValue({
            categories: [
                { id: "gosick", name: "GOSICK", kind: "media", media_type: "anime", status: "reviewed" },
                {
                    id: "isles",
                    name: "Lantern Isles",
                    kind: "universe",
                    media_type: null,
                    status: "reviewed",
                    owner: { id: "u1", username: "victorica" },
                },
            ] as unknown as Category[],
        });
        renderWithProviders(<CategoryPicker value={[]} onChange={vi.fn()} mediaTypes={MEDIA_TYPES} />);

        // when
        await user.click(screen.getByRole("combobox"));

        // then
        expect(works.useMyCategories).toHaveBeenCalledWith(8);
        expect(
            screen.getByRole("option", { name: /GOSICK.*Anime & Manga, you have written here/ }),
        ).toBeInTheDocument();
        expect(
            screen.getByRole("option", { name: /Lantern Isles.*Universe by victorica, you have written here/ }),
        ).toBeInTheDocument();
    });

    it("adds a universe the writer has written in straight away", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        works.useMyCategories.mockReturnValue({
            categories: [
                { id: "gosick", name: "GOSICK", kind: "media", media_type: "anime", status: "reviewed" },
                {
                    id: "isles",
                    name: "Lantern Isles",
                    kind: "universe",
                    media_type: null,
                    status: "reviewed",
                    owner: { id: "u1", username: "victorica" },
                },
            ] as unknown as Category[],
        });
        renderWithProviders(<CategoryPicker value={[]} onChange={onChange} mediaTypes={MEDIA_TYPES} />);

        // when
        await user.click(screen.getByRole("combobox"));
        await user.click(screen.getByRole("option", { name: /Lantern Isles/ }));

        // then
        expect(onChange).toHaveBeenCalledWith([
            expect.objectContaining({ id: "isles", kind: "universe", owner: "victorica" }),
        ]);
        expect(link.mutate).not.toHaveBeenCalled();
    });

    it("links a fandom the writer has written in the same way as one found by typing", async () => {
        // given
        const user = userEvent.setup();
        works.useMyCategories.mockReturnValue({
            categories: [
                { id: "gosick", name: "GOSICK", kind: "media", media_type: "anime", status: "reviewed" },
            ] as unknown as Category[],
        });
        renderWithProviders(<CategoryPicker value={[]} onChange={vi.fn()} mediaTypes={MEDIA_TYPES} />);

        // when
        await user.click(screen.getByRole("combobox"));
        await user.click(screen.getByRole("option", { name: /GOSICK/ }));

        // then
        expect(link.mutate).toHaveBeenCalledWith(
            "gosick",
            expect.objectContaining({ onSuccess: expect.any(Function) }),
        );
    });

    it("does not offer to add a fandom whose other name was typed exactly", async () => {
        // given
        const user = userEvent.setup();
        search.useSiteSearch.mockReturnValue({ results: [found("Umineko: When They Cry", true)] });
        renderWithProviders(<CategoryPicker value={[]} onChange={vi.fn()} mediaTypes={MEDIA_TYPES} />);

        // when
        await user.type(screen.getByRole("combobox"), "Umineko no Naku Koro ni");

        // then
        expect(screen.queryByRole("option", { name: /as a new fandom/ })).not.toBeInTheDocument();
        expect(screen.getByRole("option", { name: /Umineko: When They Cry/ })).toBeInTheDocument();
    });

    it("adds a fandom the site does not list, to be made when the story is posted", async () => {
        // given nothing matches the typed name, and the check finds no fandom by that name
        const user = userEvent.setup();
        const onChange = vi.fn();
        check.mutate.mockImplementation((_input: unknown, options: { onSuccess: (found: undefined) => void }) => {
            options.onSuccess(undefined);
        });
        renderWithProviders(<CategoryPicker value={[]} onChange={onChange} mediaTypes={MEDIA_TYPES} />);

        // when
        await user.type(screen.getByRole("combobox"), "Lantern Isles");
        await user.click(screen.getByRole("option", { name: /Add “Lantern Isles” as a new fandom/ }));
        await user.selectOptions(screen.getByRole("combobox", { name: "Media type" }), "games");
        await user.click(screen.getByRole("button", { name: "Add fandom" }));

        // then
        expect(check.mutate).toHaveBeenCalledWith(
            { name: "Lantern Isles", mediaType: "games", differentWork: false },
            expect.anything(),
        );
        expect(onChange).toHaveBeenCalledWith([
            expect.objectContaining({ name: "Lantern Isles", kind: "media", mediaType: "games", isNew: true }),
        ]);
    });

    it("offers the fandom already here when the typed one turns out to exist", async () => {
        // given the check finds the name filed under another media type
        const user = userEvent.setup();
        const onChange = vi.fn();
        const umineko = { id: "umineko", name: "Umineko: When They Cry", kind: "media", media_type: "anime" };
        check.mutate.mockImplementation((_input: unknown, options: { onSuccess: (found: unknown) => void }) => {
            options.onSuccess(umineko);
        });
        renderWithProviders(<CategoryPicker value={[]} onChange={onChange} mediaTypes={MEDIA_TYPES} />);

        // when
        await user.type(screen.getByRole("combobox"), "Uraneko");
        await user.click(screen.getByRole("option", { name: /as a new fandom/ }));
        await user.selectOptions(screen.getByRole("combobox", { name: "Media type" }), "games");
        await user.click(screen.getByRole("button", { name: "Add fandom" }));
        await user.click(screen.getByRole("button", { name: "Use it" }));

        // then
        expect(screen.queryByText(/already here as Umineko: When They Cry/)).not.toBeInTheDocument();
        expect(onChange).toHaveBeenCalledWith([expect.objectContaining({ id: "umineko", isNew: false })]);
    });
});
