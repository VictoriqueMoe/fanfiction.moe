import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextAreaField, TextField } from "../../components/FormField/controls";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { counted } from "../../domain/works";
import {
    useDeleteSeries,
    useRemoveSeriesStory,
    useReorderSeries,
    useSubscribe,
    useUnsubscribe,
    useUpdateSeries,
} from "../../hooks/mutations/shelf";
import { useSeries, useSubscriptionState } from "../../hooks/queries/shelf";
import { useAuth } from "../../hooks/useAuth";
import type { Series } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./SeriesPage.module.css";

type SeriesEditorProps = {
    series: Series;
};

function SeriesEditor({ series }: SeriesEditorProps) {
    const navigate = useNavigate();
    const [title, setTitle] = useState(series.title);
    const [summary, setSummary] = useState(series.summary);
    const [complete, setComplete] = useState(series.is_complete);
    const update = useUpdateSeries();
    const remove = useDeleteSeries();

    return (
        <PaperSheet labelledBy="series-editor-title">
            <h2 id="series-editor-title" className={styles.sheetTitle}>
                Edit the series
            </h2>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    update.mutate({ id: series.id, input: { title, summary, is_complete: complete } });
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
                    label="Summary"
                    rows={3}
                    maxLength={2000}
                    value={summary}
                    onChange={event => {
                        setSummary(event.target.value);
                    }}
                />
                <Choice
                    type="checkbox"
                    label="The series is complete"
                    checked={complete}
                    onChange={event => {
                        setComplete(event.target.checked);
                    }}
                />
                {(update.error ?? remove.error) !== null && (
                    <Banner tone="danger">
                        {errorMessage(update.error ?? remove.error, "The series could not be saved.")}
                    </Banner>
                )}
                {update.isSuccess && <p role="status">Saved.</p>}
                <div className={styles.actions}>
                    <Button type="submit" variant="primary" disabled={title.trim() === "" || update.isPending}>
                        Save
                    </Button>
                    <Button
                        variant="danger"
                        disabled={remove.isPending}
                        onClick={() => {
                            remove.mutate(series.id, {
                                onSuccess: () => {
                                    navigate("/shelf/series");
                                },
                            });
                        }}
                    >
                        Delete the series
                    </Button>
                </div>
                <p className={styles.note}>Deleting the series keeps its stories.</p>
            </form>
        </PaperSheet>
    );
}

export function SeriesPage() {
    const { seriesId = "" } = useParams();
    const { user } = useAuth();
    const { series, loading, error } = useSeries(seriesId);
    const isOwner = user !== null && series !== null && series.author.id === user.id;
    const target = { kind: "series" as const, id: seriesId };
    const { subscribed } = useSubscriptionState(target, user !== null && !isOwner && series !== null);
    const subscribe = useSubscribe();
    const unsubscribe = useUnsubscribe();
    const reorder = useReorderSeries();
    const removeStory = useRemoveSeriesStory();
    const [now] = useState(() => new Date());

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (series === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "The series could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
            </div>
        );
    }

    const stories = series.stories ?? [];
    const order = stories.map(story => story.id);
    const move = (from: number, to: number) => {
        const next = [...order];
        const [moved] = next.splice(from, 1);
        next.splice(to, 0, moved);
        reorder.mutate({ seriesId: series.id, workIds: next });
    };

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={isOwner ? [{ to: "/shelf/series", label: "Your series" }] : []}
                title={series.title}
                lede={
                    <>
                        A series by <AuthorLink author={series.author} />. {counted(stories.length, "part", "parts")}
                        {series.is_complete ? ", complete" : ", still growing"}.
                    </>
                }
                actions={
                    user !== null && !isOwner ? (
                        <Button
                            aria-pressed={subscribed}
                            disabled={subscribe.isPending || unsubscribe.isPending}
                            onClick={() => {
                                if (subscribed) {
                                    unsubscribe.mutate(target);
                                    return;
                                }

                                subscribe.mutate(target);
                            }}
                        >
                            {subscribed ? "Following" : "Follow the series"}
                        </Button>
                    ) : undefined
                }
            />
            {series.summary !== "" && (
                <p className={styles.summary} dir="auto">
                    {series.summary}
                </p>
            )}
            {(reorder.error ?? removeStory.error) !== null && (
                <Banner tone="danger">
                    {errorMessage(reorder.error ?? removeStory.error, "The series could not be changed.")}
                </Banner>
            )}
            <div className={styles.layout}>
                {stories.length === 0 ? (
                    <p className={styles.note}>
                        {isOwner ? "No parts yet. Add a story to the series from the story's page." : "No parts yet."}
                    </p>
                ) : (
                    <ol className={styles.parts}>
                        {stories.map((story, index) => (
                            <li key={story.id} className={styles.part}>
                                <p className={styles.partLabel}>Part {index + 1}</p>
                                <IndexCard work={story} now={now} />
                                {isOwner && (
                                    <div className={styles.actions}>
                                        <Button
                                            size="small"
                                            variant="ghost"
                                            disabled={index === 0 || reorder.isPending}
                                            aria-label={`Move ${story.title} earlier`}
                                            onClick={() => {
                                                move(index, index - 1);
                                            }}
                                        >
                                            Earlier
                                        </Button>
                                        <Button
                                            size="small"
                                            variant="ghost"
                                            disabled={index === stories.length - 1 || reorder.isPending}
                                            aria-label={`Move ${story.title} later`}
                                            onClick={() => {
                                                move(index, index + 1);
                                            }}
                                        >
                                            Later
                                        </Button>
                                        <Button
                                            size="small"
                                            variant="ghost"
                                            disabled={removeStory.isPending}
                                            onClick={() => {
                                                removeStory.mutate({ seriesId: series.id, workId: story.id });
                                            }}
                                        >
                                            Take out
                                        </Button>
                                    </div>
                                )}
                            </li>
                        ))}
                    </ol>
                )}
                {isOwner && <SeriesEditor key={series.updated_at} series={series} />}
            </div>
        </div>
    );
}
