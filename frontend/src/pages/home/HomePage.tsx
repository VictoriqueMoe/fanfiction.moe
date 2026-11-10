import { useState } from "react";
import { DEFAULT_FILTERS, toApiQuery } from "../../domain/filters";
import { DEFAULT_PAGE_SIZE } from "../../domain/paging";
import { useNotifications } from "../../hooks/queries/notifications";
import { useBrowse, useReadingList, useWorkList } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { LibraryHome } from "./LibraryHome";

const RECENT_QUERY = toApiQuery({ filters: DEFAULT_FILTERS, page: 1 });
const FIRST_NOTES = { offset: 0, limit: DEFAULT_PAGE_SIZE, search: "" };

const PINNED_NOTES = 2;

export function HomePage() {
    usePageTitle();
    const siteInfo = useSiteInfo();
    const { user } = useAuth();
    const [now] = useState(() => new Date());
    const signedIn = user !== null;
    const { list } = useWorkList(RECENT_QUERY);
    const { browse } = useBrowse();
    const { reading } = useReadingList(signedIn);
    const { list: notifications } = useNotifications("unread", FIRST_NOTES, signedIn);

    const notes = (notifications?.notifications ?? []).slice(0, PINNED_NOTES);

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
