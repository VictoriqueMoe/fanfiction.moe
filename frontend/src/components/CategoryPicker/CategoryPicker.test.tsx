import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import type { Category, MediaType, SearchResult } from "../../types/api";
import { CategoryPicker } from "./CategoryPicker";

const search = vi.hoisted(() => ({ useSiteSearch: vi.fn() }));
const create = vi.hoisted(() => vi.fn());

vi.mock("../../hooks/queries/search", () => ({ ...search, SEARCH_DEBOUNCE_MS: 0 }));
vi.mock("../../hooks/mutations/works", () => {
    const idle = { mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null };

    return {
        useCreateCategory: () => ({ ...idle, mutate: create }),
        useFandomForTitle: () => idle,
        useLinkFandom: () => idle,
    };
});

const MEDIA_TYPES = [
    { slug: "anime", name: "Anime & Manga" },
    { slug: "games", name: "Games" },
] as unknown as MediaType[];

function fandom(overrides: Partial<Category>): Category {
    return {
        id: "umineko",
        name: "Umineko: When They Cry",
        kind: "media",
        media_type: "anime",
        aliases: [],
        status: "reviewed",
        is_open: true,
        can_edit: false,
        ...overrides,
    };
}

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

async function openDraft(onChange = vi.fn()) {
    const user = userEvent.setup();
    renderWithProviders(<CategoryPicker value={[]} onChange={onChange} mediaTypes={MEDIA_TYPES} />);

    await user.type(screen.getByRole("combobox"), "Umineko no Naku Koro ni");
    await user.click(screen.getByRole("option", { name: /Add “Umineko no Naku Koro ni” as a new fandom/ }));
    await user.selectOptions(screen.getByLabelText("Media type"), "games");
    await user.click(screen.getByRole("button", { name: "Add fandom" }));

    return { user, onChange };
}

function answerWith(category: Category) {
    create.mockImplementation((_input: unknown, options: { onSuccess: (created: Category) => void }) => {
        options.onSuccess(category);
    });
}

beforeEach(() => {
    create.mockReset();
    search.useSiteSearch.mockReturnValue({ results: [] });
});

describe("CategoryPicker", () => {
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

    it("offers the fandom already here instead of adding a second one", async () => {
        // given
        answerWith(fandom({ already_existed: true }));

        // when
        const { user, onChange } = await openDraft();

        // then
        expect(screen.getByRole("alert")).toHaveTextContent("already here as Umineko: When They Cry (Anime & Manga)");
        expect(screen.queryByRole("button", { name: "Add fandom" })).not.toBeInTheDocument();

        await user.click(screen.getByRole("button", { name: "Use it" }));
        expect(onChange).toHaveBeenCalledWith([expect.objectContaining({ id: "umineko", mediaType: "anime" })]);
    });

    it("adds it anyway when the author says it is a different work", async () => {
        // given
        answerWith(fandom({ already_existed: true }));
        const { user, onChange } = await openDraft();
        answerWith(fandom({ id: "film", name: "Umineko no Naku Koro ni", media_type: "games" }));

        // when
        await user.click(screen.getByRole("button", { name: "This is a different work" }));

        // then
        expect(create).toHaveBeenLastCalledWith(
            { name: "Umineko no Naku Koro ni", mediaType: "games", differentWork: true },
            expect.anything(),
        );
        expect(onChange).toHaveBeenCalledWith([expect.objectContaining({ id: "film" })]);
    });
});
