import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import type { MediaType, SearchResult } from "../../types/api";
import { CategoryPicker } from "./CategoryPicker";

const search = vi.hoisted(() => ({ useSiteSearch: vi.fn() }));

vi.mock("../../hooks/queries/search", () => ({ ...search, SEARCH_DEBOUNCE_MS: 0 }));
vi.mock("../../hooks/mutations/works", () => {
    const idle = { mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null };

    return {
        useFandomForTitle: () => idle,
        useLinkFandom: () => idle,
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

    it("offers no way to add a fandom the site does not list", async () => {
        // given nothing matches the typed name
        const user = userEvent.setup();
        renderWithProviders(<CategoryPicker value={[]} onChange={vi.fn()} mediaTypes={MEDIA_TYPES} />);

        // when
        await user.type(screen.getByRole("combobox"), "Lantern Isles");

        // then
        expect(screen.queryByRole("option")).not.toBeInTheDocument();
        expect(screen.getByText(/A fandom that is not listed cannot be added by hand/)).toBeInTheDocument();
    });
});
