import { useParams } from "react-router";
import { errorStatus } from "../utils/errorMessage";
import { useProfile } from "./queries/profile";
import { useAuth } from "./useAuth";

export function useMemberProfile() {
    const { username = "" } = useParams();
    const loaded = useProfile(username);
    const { user } = useAuth();

    return {
        ...loaded,
        username,
        isSelf: loaded.profile !== null && user !== null && loaded.profile.id === user.id,
        viewerId: user?.id ?? null,
        missing: errorStatus(loaded.error) === 404,
    };
}
