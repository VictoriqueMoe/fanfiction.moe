import { useState } from "react";
import { isUnseen } from "../../domain/announcements";
import { toApiQuery } from "../../domain/filters";
import { DEFAULT_PAGE_SIZE } from "../../domain/paging";
import { useLatestAnnouncement } from "../../hooks/queries/announcements";
import { useNotifications } from "../../hooks/queries/notifications";
import { useBrowse, useReadingList, useWorkList } from "../../hooks/queries/works";
import { useAnnouncementSeen } from "../../hooks/useAnnouncementSeen";
import { useAuth } from "../../hooks/useAuth";
import { useIsMobile } from "../../hooks/useIsMobile";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useReaderFilters } from "../../hooks/useReaderFilters";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { LibraryHome } from "./LibraryHome";
import { MobileLibraryHome } from "./MobileLibraryHome";

const FIRST_NOTES = { offset: 0, limit: DEFAULT_PAGE_SIZE, search: "" };

const PINNED_NOTES = 2;

export function HomePage() {
    usePageTitle();
    const siteInfo = useSiteInfo();
    const isMobile = useIsMobile();
    const { user } = useAuth();
    const [now] = useState(() => new Date());
    const signedIn = user !== null;
    const defaults = useReaderFilters();
    const { list, error: worksError } = useWorkList(toApiQuery({ filters: defaults, page: 1 }));
    const { browse } = useBrowse();
    const { reading } = useReadingList(signedIn);
    const { list: notifications } = useNotifications("unread", FIRST_NOTES, signedIn);

    const { announcement } = useLatestAnnouncement();
    const { seenId, markSeen } = useAnnouncementSeen();

    const notes = (notifications?.notifications ?? []).slice(0, PINNED_NOTES);
    const Home = isMobile ? MobileLibraryHome : LibraryHome;

    return (
        <Home
            description={siteInfo.site_description}
            reader={user === null ? null : user.display_name || user.username}
            works={list?.fanfics ?? []}
            loaded={list !== null}
            worksError={worksError}
            mediaTypes={browse?.media_types ?? []}
            universes={browse?.universes ?? null}
            noFandom={browse?.no_fandom ?? null}
            reading={reading}
            now={now}
            notes={notes}
            announcement={isUnseen(announcement, seenId) ? announcement : null}
            onDismissAnnouncement={markSeen}
        />
    );
}
