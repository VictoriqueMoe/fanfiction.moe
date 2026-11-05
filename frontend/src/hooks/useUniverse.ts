import { useParams } from "react-router";
import { errorStatus } from "../utils/errorMessage";
import { useCategory } from "./queries/works";
import { useAuth } from "./useAuth";

export function useUniverse() {
    const { universeId = "" } = useParams();
    const loaded = useCategory(universeId);
    const universe = loaded.category?.kind === "universe" ? loaded.category : null;
    const { user } = useAuth();

    return {
        ...loaded,
        universe,
        isOwner: universe !== null && user !== null && universe.owner?.id === user.id,
        missing: errorStatus(loaded.error) === 404 || (loaded.category !== null && universe === null),
    };
}
