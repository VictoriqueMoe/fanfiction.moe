import { useState } from "react";
import { DEFAULT_FILTERS, toApiQuery } from "../../domain/filters";
import { useNotifications } from "../../hooks/queries/notifications";
import { useBrowse, useReadingList, useWorkList } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { LibraryHome } from "./LibraryHome";

const RECENT_QUERY = toApiQuery({ filters: DEFAULT_FILTERS, page: 1 });

const PINNED_NOTES = 2;

export function HomePage() {
    const siteInfo = useSiteInfo();
    const { user } = useAuth();
    const [now] = useState(() => new Date());
    const signedIn = user !== null;
    const { list } = useWorkList(RECENT_QUERY);
    const { browse } = useBrowse();
    const { reading } = useReadingList(signedIn);
    const { list: notifications } = useNotifications(0, signedIn);

    const notes = (notifications?.notifications ?? []).filter(note => !note.read).slice(0, PINNED_NOTES);

    return (
        <LibraryHome
            description={siteInfo.site_description}
            reader={user === null ? null : user.display_name || user.username}
            works={list?.fanfics ?? []}
            loaded={list !== null}
            mediaTypes={browse?.media_types ?? []}
            universes={browse?.universes ?? null}
            reading={reading}
            now={now}
            notes={notes}
        />
    );
}
