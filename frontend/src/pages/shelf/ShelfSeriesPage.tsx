import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextAreaField, TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { counted } from "../../domain/works";
import { useCreateSeries } from "../../hooks/mutations/shelf";
import { useUserSeries } from "../../hooks/queries/shelf";
import { useAuth } from "../../hooks/useAuth";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Shelf.module.css";

export function ShelfSeriesPage() {
    const { user } = useAuth();
    const navigate = useNavigate();
    const { series, loading, error } = useUserSeries(user?.username ?? "");
    const create = useCreateSeries();
    const [title, setTitle] = useState("");
    const [summary, setSummary] = useState("");

    return (
        <section aria-label="Your series" className={styles.section}>
            <div className={styles.groups}>
                <PaperSheet labelledBy="your-series-title">
                    <h2 id="your-series-title" className={styles.sheetTitle}>
                        Your series
                    </h2>
                    {error !== null && (
                        <Banner tone="danger">{errorMessage(error, "Your series could not be loaded.")}</Banner>
                    )}
                    {loading && <p role="status">Loading…</p>}
                    {!loading && series.length === 0 && (
                        <p className={styles.reach}>
                            A series is your own stories in reading order. Start one here, then add stories from their
                            pages.
                        </p>
                    )}
                    {series.length > 0 && (
                        <ul className={styles.list}>
                            {series.map(entry => (
                                <li key={entry.id} className={styles.row}>
                                    <Link to={`/series/${entry.id}`} dir="auto">
                                        {entry.title}
                                    </Link>
                                    <span className={styles.reach}>
                                        {counted(entry.story_count, "story", "stories")}
                                        {entry.is_complete ? ", complete" : ""}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    )}
                </PaperSheet>
                <PaperSheet labelledBy="new-series-title">
                    <h2 id="new-series-title" className={styles.sheetTitle}>
                        Start a series
                    </h2>
                    <form
                        className={styles.form}
                        onSubmit={event => {
                            event.preventDefault();
                            create.mutate(
                                { title, summary, is_complete: false },
                                {
                                    onSuccess: created => {
                                        navigate(`/series/${created.id}`);
                                    },
                                },
                            );
                        }}
                    >
                        <TextField
                            label="Title"
                            maxLength={200}
                            value={title}
                            onChange={event => {
                                setTitle(event.target.value);
                            }}
                        />
                        <TextAreaField
                            label="Summary (optional)"
                            rows={3}
                            maxLength={2000}
                            value={summary}
                            onChange={event => {
                                setSummary(event.target.value);
                            }}
                        />
                        {create.error !== null && (
                            <Banner tone="danger">
                                {errorMessage(create.error, "The series could not be started.")}
                            </Banner>
                        )}
                        <div className={styles.actions}>
                            <Button type="submit" variant="primary" disabled={title.trim() === "" || create.isPending}>
                                Start the series
                            </Button>
                        </div>
                    </form>
                </PaperSheet>
            </div>
        </section>
    );
}
