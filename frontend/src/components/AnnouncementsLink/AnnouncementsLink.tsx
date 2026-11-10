import { useUnseenAnnouncement } from "../../hooks/useAnnouncementSeen";
import { TextLink, type TextLinkTone } from "../TextLink/TextLink";
import styles from "./AnnouncementsLink.module.css";

export type AnnouncementsLinkProps = {
    tone?: TextLinkTone;
};

export function AnnouncementsLink({ tone = "default" }: AnnouncementsLinkProps) {
    const fresh = useUnseenAnnouncement();

    return (
        <TextLink to="/announcements" tone={tone}>
            Announcements
            {fresh && (
                <>
                    <span className={styles.badge} aria-hidden="true">
                        New
                    </span>
                    <span className="visually-hidden">, something new</span>
                </>
            )}
        </TextLink>
    );
}
