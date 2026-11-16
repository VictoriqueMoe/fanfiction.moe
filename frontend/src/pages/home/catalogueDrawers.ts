import type { CatalogueDrawerProps } from "../../components/library/CatalogueDrawer/CatalogueDrawer";
import { counted, countFormat } from "../../domain/works";
import type { MediaType } from "../../types/api";

function drawerCount(count: number, universes: boolean): string {
    const noun = universes ? "world" : "fandom";

    return `${countFormat.format(count)} ${count === 1 ? noun : `${noun}s`}`;
}

export function catalogueDrawers(
    mediaTypes: readonly MediaType[],
    universes: MediaType | null,
    noFandom: MediaType | null,
): CatalogueDrawerProps[] {
    const drawers = [...mediaTypes, universes, noFandom].filter(drawer => drawer !== null);

    return drawers.map(drawer => ({
        to: drawer.slug === universes?.slug ? "/browse/universes" : `/browse/${drawer.slug}`,
        name: drawer.name,
        count:
            drawer.slug === noFandom?.slug
                ? counted(drawer.story_count, "story", "stories")
                : drawerCount(drawer.category_count, drawer.slug === universes?.slug),
    }));
}
