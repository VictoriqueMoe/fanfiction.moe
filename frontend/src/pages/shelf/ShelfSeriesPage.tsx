import { useId, useState } from "react";
import { Link, useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { CoverPicker } from "../../components/CoverPicker/CoverPicker";
import { TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { Modal } from "../../components/Modal/Modal";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { applyCover, type CoverChoice } from "../../domain/posting";
import { countedWithHidden, formatDate } from "../../domain/works";
import { useCreateSeries, useUploadSeriesCover } from "../../hooks/mutations/shelf";
import { useUserSeries } from "../../hooks/queries/shelf";
import { useAuth } from "../../hooks/useAuth";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Shelf.module.css";

type StartSeriesDialogProps = {
    onClose: () => void;
};

function StartSeriesDialog({ onClose }: StartSeriesDialogProps) {
    const navigate = useNavigate();
    const create = useCreateSeries();
    const uploadCover = useUploadSeriesCover();
    const formId = useId();
    const [title, setTitle] = useState("");
    const [summary, setSummary] = useState("");
    const [cover, setCover] = useState<CoverChoice>({ kind: "keep" });
    const [caption, setCaption] = useState("");

    return (
        <Modal
            isOpen
            title="Start a series"
            onClose={onClose}
            footer={
                <>
                    <Button onClick={onClose}>Cancel</Button>
                    <Button
                        type="submit"
                        form={formId}
                        variant="primary"
                        disabled={title.trim() === "" || create.isPending || uploadCover.isPending}
                    >
                        Start the series
                    </Button>
                </>
            }
        >
            <form
                id={formId}
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    create.mutate(
                        { title, summary, cover_caption: caption, is_complete: false },
                        {
                            onSuccess: created => {
                                applyCover(
                                    cover,
                                    file => uploadCover.mutateAsync({ seriesId: created.id, file }),
                                    () => Promise.resolve(),
                                )
                                    .then(() => {
                                        navigate(`/series/${created.id}`);
                                    })
                                    .catch((error: unknown) => {
                                        navigate(`/series/${created.id}`, {
                                            state: {
                                                coverError: errorMessage(error, "the picture could not be uploaded"),
                                            },
                                        });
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
                <SimpleTextEditor
                    label="Summary (optional)"
                    rows={3}
                    maxLength={2000}
                    value={summary}
                    onChange={setSummary}
                />
                <CoverPicker
                    current={null}
                    value={cover}
                    onChange={setCover}
                    caption={caption}
                    onCaptionChange={setCaption}
                    when="when you start the series"
                />
                {create.error !== null && (
                    <Banner tone="danger">{errorMessage(create.error, "The series could not be started.")}</Banner>
                )}
            </form>
        </Modal>
    );
}

export function ShelfSeriesPage() {
    usePageTitle("Your shelf: Your series");
    const { user } = useAuth();
    const table = usePagedList();
    const { list, loading, error } = useUserSeries(user?.username ?? "", table.query);
    const [starting, setStarting] = useState(false);
    const series = list?.series ?? [];

    return (
        <section aria-label="Your series" className={styles.section}>
            <PaperSheet labelledBy="your-series-title">
                <div className={styles.sheetHead}>
                    <div>
                        <h2 id="your-series-title" className={styles.sheetTitle}>
                            Your series
                        </h2>
                        <p className={styles.reach}>
                            Your own stories in reading order. Readers who follow a series are told when it gets a new
                            part.
                        </p>
                    </div>
                    <Button
                        variant="primary"
                        onClick={() => {
                            setStarting(true);
                        }}
                    >
                        Start a series
                    </Button>
                </div>
                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "Your series could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
                <PaginatedTable
                    label="Your series"
                    table={table}
                    total={list?.total ?? null}
                    searchLabel="Search your series"
                    empty="You have not started a series yet. Start one, then add your stories to it."
                >
                    <ul className={styles.seriesRows}>
                        {series.map(entry => (
                            <li key={entry.id} className={styles.seriesRow}>
                                <div className={styles.seriesName}>
                                    {entry.cover_image_url !== undefined && (
                                        <img
                                            src={entry.cover_image_url}
                                            alt=""
                                            loading="lazy"
                                            className={styles.seriesCover}
                                        />
                                    )}
                                    <Link to={`/series/${entry.id}`} dir="auto">
                                        {entry.title}
                                    </Link>
                                    {entry.summary !== "" && (
                                        <SimpleText html={entry.summary} className={styles.seriesSummary} />
                                    )}
                                </div>
                                <span className={styles.reach}>
                                    {countedWithHidden(entry.story_count, entry.hidden_count, "story", "stories")}
                                </span>
                                <span className={styles.reach}>{entry.is_complete ? "Complete" : "Still growing"}</span>
                                <span className={styles.reach}>Updated {formatDate(entry.updated_at)}</span>
                            </li>
                        ))}
                    </ul>
                </PaginatedTable>
            </PaperSheet>
            {starting && (
                <StartSeriesDialog
                    onClose={() => {
                        setStarting(false);
                    }}
                />
            )}
        </section>
    );
}
