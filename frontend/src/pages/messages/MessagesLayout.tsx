import { NavLink, useMatch } from "react-router";
import { HeldOutlet } from "../../components/HeldOutlet/HeldOutlet";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { otherMember } from "../../domain/chat";
import { formatDate } from "../../domain/works";
import { useChatRooms } from "../../hooks/queries/chat";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Messages.module.css";

export function MessagesLayout() {
    const { user } = useAuth();
    const { rooms, loading, error } = useChatRooms(user !== null);
    const thread = useMatch("/messages/:roomId");
    const letterTo = useMatch("/messages/to/:userId");
    const reading = thread !== null || letterTo !== null;

    return (
        <div className={styles.page}>
            <PageTitle
                title="Letters"
                lede="Private letters between members. Only the two of you can read them."
                actions={
                    <ButtonLink to="/messages/new" variant="primary">
                        Write a letter
                    </ButtonLink>
                }
            />
            <div className={[styles.desk, reading ? styles.reading : ""].join(" ")}>
                <nav aria-label="Your letters" className={styles.pigeonholes}>
                    {error !== null && (
                        <Banner tone="danger">{errorMessage(error, "Your letters could not be loaded.")}</Banner>
                    )}
                    {loading && <p role="status">Loading…</p>}
                    {!loading && rooms.length === 0 && (
                        <p className={styles.empty}>
                            No letters yet. Write to someone from their profile or with Write a letter.
                        </p>
                    )}
                    <ul className={styles.envelopes}>
                        {rooms.map(room => {
                            const other = user === null ? null : otherMember(room, user.id);
                            const name = other === null ? "A member who left" : other.display_name || other.username;

                            return (
                                <li key={room.id}>
                                    <NavLink
                                        to={`/messages/${room.id}`}
                                        className={({ isActive }) =>
                                            [
                                                styles.envelope,
                                                isActive ? styles.open : "",
                                                room.unread ? styles.unread : "",
                                            ].join(" ")
                                        }
                                    >
                                        <span className={styles.envelopeName} dir="auto">
                                            {name}
                                        </span>
                                        {other !== null && (
                                            <span className={styles.envelopeHandle}>@{other.username}</span>
                                        )}
                                        <span className={styles.envelopeDate}>
                                            {room.last_message_at === undefined
                                                ? "no letters yet"
                                                : formatDate(room.last_message_at)}
                                        </span>
                                        {room.unread && (
                                            <span className={styles.seal} role="img" aria-label="Unread">
                                                new
                                            </span>
                                        )}
                                    </NavLink>
                                </li>
                            );
                        })}
                    </ul>
                </nav>
                <div className={styles.thread}>
                    <HeldOutlet />
                </div>
            </div>
        </div>
    );
}

export function MessagesIndex() {
    usePageTitle("Letters");

    return <p className={styles.pick}>Pick a letter on the left, or write a new one.</p>;
}
