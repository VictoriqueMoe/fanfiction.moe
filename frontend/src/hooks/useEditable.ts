import { useParams } from "react-router";
import { useCharacterProfile } from "./queries/universes";
import { useCategory, useWork } from "./queries/works";

export type EditableResource = "story" | "storyChapters" | "universe" | "character";

export type Editable = {
    loading: boolean;
    allowed: boolean;
};

export function useEditable(resource: EditableResource): Editable {
    const { workId = "", universeId = "", characterId = "" } = useParams();
    const story = useWork(resource === "story" || resource === "storyChapters" ? workId : "");
    const universe = useCategory(resource === "universe" ? universeId : "");
    const character = useCharacterProfile(resource === "character" ? characterId : "");

    if (resource === "story") {
        return { loading: story.loading, allowed: story.work?.can_edit === true };
    }

    if (resource === "storyChapters") {
        return { loading: story.loading, allowed: story.work?.can_add_chapter === true };
    }

    if (resource === "universe") {
        return {
            loading: universe.loading,
            allowed: universe.category?.kind === "universe" && universe.category.can_edit,
        };
    }

    return { loading: character.loading, allowed: character.character?.can_edit === true };
}
