import { useParams } from "react-router";
import { errorStatus } from "../utils/errorMessage";
import { useCategory } from "./queries/works";

export function useUniverse() {
    const { universeId = "" } = useParams();
    const loaded = useCategory(universeId);
    const universe = loaded.category?.kind === "universe" ? loaded.category : null;

    return {
        ...loaded,
        universe,
        isOwner: universe?.can_edit === true,
        missing: errorStatus(loaded.error) === 404 || (loaded.category !== null && universe === null),
    };
}
