import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { formatDate } from "../../domain/works";
import { useAddBannedGif, useRemoveBannedGif } from "../../hooks/mutations/admin";
import { useBannedGifs } from "../../hooks/queries/admin";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

export function AdminBannedGifsPage() {
    usePageTitle("Back office: Banned GIFs");
    const { bans, loading, error } = useBannedGifs();
    const add = useAddBannedGif();
    const remove = useRemoveBannedGif();
    const [input, setInput] = useState("");
    const [reason, setReason] = useState("");

    return (
        <section className={styles.section} aria-labelledby="banned-gifs-title">
            <h2 id="banned-gifs-title">Banned GIFs</h2>
            <p className={styles.muted}>
                A banned GIF, or any GIF from a banned Giphy channel, is left out of GIF search and refused in comments.
            </p>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    add.mutate(
                        { input: input.trim(), reason: reason.trim() },
                        {
                            onSuccess: () => {
                                setInput("");
                                setReason("");
                            },
                        },
                    );
                }}
            >
                <TextField
                    label="GIF or channel"
                    hint="Paste a Giphy link to a GIF or a channel, or a GIF's ID."
                    value={input}
                    onChange={event => {
                        setInput(event.target.value);
                    }}
                />
                <TextField
                    label="Reason (optional)"
                    value={reason}
                    onChange={event => {
                        setReason(event.target.value);
                    }}
                />
                <div className={styles.actions}>
                    <Button type="submit" variant="primary" disabled={input.trim() === "" || add.isPending}>
                        Ban it
                    </Button>
                </div>
            </form>
            {add.error !== null && (
                <Banner tone="danger" takeFocus>
                    {errorMessage(add.error, "The ban could not be added.")}
                </Banner>
            )}
            {remove.error !== null && (
                <Banner tone="danger">{errorMessage(remove.error, "The ban could not be lifted.")}</Banner>
            )}
            {error !== null && <Banner tone="danger">{errorMessage(error, "The bans could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading bans…</p>}
            {!loading && bans.length === 0 && error === null && <p className={styles.muted}>Nothing is banned.</p>}
            {bans.length > 0 && (
                <ul className={styles.rows}>
                    {bans.map(ban => (
                        <li key={`${ban.kind}:${ban.value}`} className={styles.entry}>
                            <div className={styles.entryHead}>
                                <strong>
                                    {ban.kind === "gif" ? "GIF" : "Channel"}{" "}
                                    <span className={styles.code}>{ban.value}</span>
                                </strong>
                                <Button
                                    size="small"
                                    variant="ghost"
                                    disabled={remove.isPending}
                                    onClick={() => {
                                        remove.mutate(ban);
                                    }}
                                >
                                    Lift the ban
                                </Button>
                            </div>
                            <span className={styles.muted}>
                                {formatDate(ban.created_at)}
                                {ban.reason !== "" && `: ${ban.reason}`}
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}
