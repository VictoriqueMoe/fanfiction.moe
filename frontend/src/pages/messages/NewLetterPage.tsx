import { useState } from "react";
import { Link, Navigate, useNavigate, useParams } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { Combobox } from "../../components/Combobox/Combobox";
import { LetterComposer } from "../../components/LetterComposer/LetterComposer";
import { authorName } from "../../domain/works";
import { useSendFirstDM } from "../../hooks/mutations/chat";
import { useResolveDM } from "../../hooks/queries/chat";
import { useSiteSearch } from "../../hooks/queries/search";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Messages.module.css";

const PICKER_RESULTS = 8;

export function NewLetterPage() {
    usePageTitle("A new letter");
    const navigate = useNavigate();
    const { user } = useAuth();
    const [query, setQuery] = useState("");
    const found = useSiteSearch(query, "user", "", PICKER_RESULTS, 0);
    const people = found.results.filter(person => person.id !== user?.id);

    return (
        <section aria-labelledby="new-letter-title" className={styles.sheet}>
            <header className={styles.threadHead}>
                <Link to="/messages" className={styles.back}>
                    ← Letters
                </Link>
                <h2 id="new-letter-title" className={styles.threadTitle}>
                    A new letter
                </h2>
            </header>
            <Combobox
                label="To"
                hint="Start typing their name."
                placeholder="Search members"
                search={() => people}
                onQueryChange={setQuery}
                describe={person => ({
                    id: person.id,
                    label: authorName(person.author),
                    hint: `@${person.author.username}`,
                })}
                onSelect={person => {
                    navigate(`/messages/to/${person.id}`);
                }}
            />
        </section>
    );
}

export function LetterToPage() {
    const { userId = "" } = useParams();
    const navigate = useNavigate();
    const { resolved, loading, error } = useResolveDM(userId);
    const send = useSendFirstDM();
    usePageTitle(resolved === null ? "A new letter" : `A letter to ${authorName(resolved.recipient)}`);

    if (resolved?.room) {
        return <Navigate to={`/messages/${resolved.room.id}`} replace />;
    }

    if (loading) {
        return <p role="status">Loading…</p>;
    }

    if (error !== null || resolved === null) {
        return (
            <section className={styles.sheet}>
                <Banner tone="info">{errorMessage(error, "You cannot write to this member.")}</Banner>
                <p>
                    <Link to="/messages">Back to your letters</Link>
                </p>
            </section>
        );
    }

    const name = authorName(resolved.recipient);

    return (
        <section aria-labelledby="letter-to-title" className={styles.sheet}>
            <header className={styles.threadHead}>
                <Link to="/messages" className={styles.back}>
                    ← Letters
                </Link>
                <h2 id="letter-to-title" className={styles.threadTitle} dir="auto">
                    To <AuthorLink author={resolved.recipient} />
                </h2>
            </header>
            <p className={styles.pick}>Your first letter starts the conversation.</p>
            <div className={styles.composer}>
                <LetterComposer
                    label={`Write to ${name}`}
                    replyTo={null}
                    onCancelReply={() => undefined}
                    onSend={draft =>
                        send
                            .mutateAsync({
                                recipientId: userId,
                                body: draft.body,
                                files: draft.files,
                                clientNonce: crypto.randomUUID(),
                            })
                            .then(sent => {
                                navigate(`/messages/${sent.room.id}`, { replace: true });
                            })
                    }
                />
            </div>
        </section>
    );
}
