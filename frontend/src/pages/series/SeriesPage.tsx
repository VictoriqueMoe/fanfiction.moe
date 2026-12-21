import { useId, useState } from "react";
import { useLocation, useNavigate, useParams } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { ConfirmDialog } from "../../components/ConfirmDialog/ConfirmDialog";
import { CoverPicker } from "../../components/CoverPicker/CoverPicker";
import { TextField } from "../../components/FormField/controls";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { CoverCaption } from "../../components/CoverCaption/CoverCaption";
import { Polaroid } from "../../components/library/Polaroid/Polaroid";
import { Modal } from "../../components/Modal/Modal";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { applyCover, type CoverChoice, coverErrorFrom } from "../../domain/posting";
import { countedWithHidden } from "../../domain/works";
import {
    useDeleteSeries,
    useRemoveSeriesCover,
    useRemoveSeriesStory,
    useReorderSeries,
    useSubscribe,
    useUnsubscribe,
    useUpdateSeries,
    useUploadSeriesCover,
} from "../../hooks/mutations/shelf";
import { useSeries, useSubscriptionState } from "../../hooks/queries/shelf";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import type { Series } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import { AddStoriesSheet } from "./AddStoriesSheet";
import styles from "./SeriesPage.module.css";

type EditSeriesDialogProps = {
    series: Series;
    onClose: () => void;
};

function EditSeriesDialog({ series, onClose }: EditSeriesDialogProps) {
    const navigate = useNavigate();
    const formId = useId();
    const [title, setTitle] = useState(series.title);
    const [summary, setSummary] = useState(series.summary);
    const [complete, setComplete] = useState(series.is_complete);
    const [cover, setCover] = useState<CoverChoice>({ kind: "keep" });
    const [caption, setCaption] = useState(series.cover_caption ?? "");
    const [coverError, setCoverError] = useState<unknown>(null);
    const update = useUpdateSeries();
    const remove = useDeleteSeries();
    const uploadCover = useUploadSeriesCover();
    const removeCover = useRemoveSeriesCover();
    const saving = update.isPending || uploadCover.isPending || removeCover.isPending;
    const [deleting, setDeleting] = useState(false);

    if (deleting) {
        return (
            <ConfirmDialog
                isOpen
                title={`Delete ${series.title}?`}
                confirm="Delete the series"
                keep="Keep it"
                pending={remove.isPending}
                error={remove.error}
                fallback="The series could not be deleted."
                onConfirm={() => {
                    remove.mutate(series.id, {
                        onSuccess: () => {
                            navigate("/shelf/series");
                        },
                    });
                }}
                onClose={() => {
                    setDeleting(false);
                    remove.reset();
                }}
            >
                <p>The series is removed for good. Its stories stay where they are, outside any series.</p>
            </ConfirmDialog>
        );
    }

    return (
        <Modal
            isOpen
            title="Edit the series"
            onClose={onClose}
            footer={
                <>
                    <Button
                        variant="danger"
                        aria-haspopup="dialog"
                        onClick={() => {
                            setDeleting(true);
                        }}
                    >
                        Delete the series
                    </Button>
                    <Button onClick={onClose}>Cancel</Button>
                    <Button type="submit" form={formId} variant="primary" disabled={title.trim() === "" || saving}>
                        Save
                    </Button>
                </>
            }
        >
            <form
                id={formId}
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    setCoverError(null);
                    update.mutate(
                        { id: series.id, input: { title, summary, cover_caption: caption, is_complete: complete } },
                        {
                            onSuccess: () => {
                                applyCover(
                                    cover,
                                    file => uploadCover.mutateAsync({ seriesId: series.id, file }),
                                    () => removeCover.mutateAsync(series.id),
                                )
                                    .then(onClose)
                                    .catch((error: unknown) => {
                                        setCoverError(error);
                                    });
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
                <SimpleTextEditor label="Summary" rows={3} maxLength={2000} value={summary} onChange={setSummary} />
                <Choice
                    type="checkbox"
                    label="The series is complete"
                    checked={complete}
                    onChange={event => {
                        setComplete(event.target.checked);
                    }}
                />
                <CoverPicker
                    current={series.cover_image_url ?? null}
                    value={cover}
                    onChange={setCover}
                    caption={caption}
                    onCaptionChange={setCaption}
                    when="when you save the series"
                />
                {(update.error ?? remove.error) !== null && (
                    <Banner tone="danger">
                        {errorMessage(update.error ?? remove.error, "The series could not be saved.")}
                    </Banner>
                )}
                {coverError !== null && (
                    <Banner tone="danger">
                        The series was saved, but its cover was not (
                        {errorMessage(coverError, "the picture could not be uploaded")}
                        ).
                    </Banner>
                )}
                <p className={styles.note}>Deleting the series keeps its stories.</p>
            </form>
        </Modal>
    );
}

export function SeriesPage() {
    const { seriesId = "" } = useParams();
    const { user } = useAuth();
    const { series, loading, error } = useSeries(seriesId);
    usePageTitle(series?.title);
    const isOwner = user !== null && series !== null && series.author.id === user.id;
    const target = { kind: "series" as const, id: seriesId };
    const { subscribed } = useSubscriptionState(target, user !== null && !isOwner && series !== null);
    const subscribe = useSubscribe();
    const unsubscribe = useUnsubscribe();
    const reorder = useReorderSeries();
    const removeStory = useRemoveSeriesStory();
    const [now] = useState(() => new Date());
    const [editing, setEditing] = useState(false);
    const [leaving, setLeaving] = useState<{ id: string; title: string } | null>(null);
    const coverError = coverErrorFrom(useLocation().state);

    const closeLeaving = () => {
        setLeaving(null);
        removeStory.reset();
    };

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (series === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <ReadLimitNotice error={error}>
                        <Banner tone="danger">{errorMessage(error, "The series could not be loaded.")}</Banner>
                    </ReadLimitNotice>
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
                        A series by <AuthorLink author={series.author} />.{" "}
                        {countedWithHidden(stories.length, series.hidden_count, "part", "parts")}
                        {series.is_complete ? ", complete" : ", still growing"}.
                    </>
                }
                actions={
                    user === null ? undefined : (
                        <>
                            {isOwner && (
                                <Button
                                    onClick={() => {
                                        setEditing(true);
                                    }}
                                >
                                    Edit the series
                                </Button>
                            )}
                            {!isOwner && (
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
                            )}
                        </>
                    )
                }
            />
            {coverError !== null && (
                <Banner tone="danger" takeFocus>
                    The series was started, but its cover was not ({coverError}). Choose it again under Edit the series.
                </Banner>
            )}
            {(series.summary !== "" || series.cover_image_url !== undefined) && (
                <div className={styles.intro}>
                    {series.cover_image_url !== undefined && (
                        <Polaroid
                            src={series.cover_image_url}
                            fastener="tape"
                            caption={<CoverCaption caption={series.cover_caption} title={series.title} />}
                            className={styles.cover}
                        />
                    )}
                    {series.summary !== "" && <SimpleText html={series.summary} className={styles.summary} />}
                </div>
            )}
            {reorder.error !== null && (
                <Banner tone="danger">{errorMessage(reorder.error, "The series could not be changed.")}</Banner>
            )}
            {stories.length === 0 && series.hidden_count === 0 && !isOwner && (
                <p className={styles.note}>No parts yet.</p>
            )}
            {stories.length > 0 && (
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
                                        aria-haspopup="dialog"
                                        onClick={() => {
                                            setLeaving(story);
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
            {isOwner && <AddStoriesSheet series={series} />}
            <ConfirmDialog
                isOpen={leaving !== null}
                title={`Take ${leaving?.title ?? "this story"} out of the series?`}
                confirm="Take it out"
                keep="Leave it in"
                pending={removeStory.isPending}
                error={removeStory.error}
                fallback="The story could not be taken out."
                onConfirm={() => {
                    if (leaving !== null) {
                        removeStory.mutate({ seriesId: series.id, workId: leaving.id }, { onSuccess: closeLeaving });
                    }
                }}
                onClose={closeLeaving}
            >
                <p>The story itself is not deleted. You can add it back at any time.</p>
            </ConfirmDialog>
            {editing && (
                <EditSeriesDialog
                    series={series}
                    onClose={() => {
                        setEditing(false);
                    }}
                />
            )}
        </div>
    );
}
