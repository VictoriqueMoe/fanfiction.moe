import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { type SelectOption, SelectField, TextField } from "../../components/FormField/controls";
import { Modal } from "../../components/Modal/Modal";
import { LARGEST_PAGE_SIZE } from "../../domain/paging";
import { useAddSeriesStory, useCreateSeries } from "../../hooks/mutations/shelf";
import { useUserSeries } from "../../hooks/queries/shelf";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./SeriesPicker.module.css";

export type SeriesPickerProps = {
    workId: string;
    authorUsername: string;
    onClose: () => void;
};

const NEW_SERIES = "new";
const ALL_SERIES = { offset: 0, limit: LARGEST_PAGE_SIZE, search: "" };

export function SeriesPicker({ workId, authorUsername, onClose }: SeriesPickerProps) {
    const { list } = useUserSeries(authorUsername, ALL_SERIES);
    const series = list?.series ?? [];
    const [choice, setChoice] = useState(NEW_SERIES);
    const [title, setTitle] = useState("");
    const create = useCreateSeries();
    const add = useAddSeriesStory();
    const failure = create.error ?? add.error;
    const options: readonly SelectOption[] = [
        { value: NEW_SERIES, label: "A new series" },
        ...series.map(entry => ({ value: entry.id, label: entry.title })),
    ];
    const busy = create.isPending || add.isPending;

    return (
        <Modal
            isOpen
            title="Add to a series"
            onClose={onClose}
            footer={
                <>
                    <Button onClick={onClose}>Cancel</Button>
                    <Button
                        variant="primary"
                        disabled={busy || (choice === NEW_SERIES && title.trim() === "")}
                        onClick={() => {
                            if (choice !== NEW_SERIES) {
                                add.mutate({ seriesId: choice, workId }, { onSuccess: onClose });
                                return;
                            }

                            create.mutate(
                                { title, summary: "", cover_caption: "", is_complete: false },
                                {
                                    onSuccess: created => {
                                        add.mutate({ seriesId: created.id, workId }, { onSuccess: onClose });
                                    },
                                },
                            );
                        }}
                    >
                        Add it
                    </Button>
                </>
            }
        >
            <div className={styles.body}>
                <p className={styles.note}>
                    The story goes in as the newest part. You can reorder parts on the series page.
                </p>
                <SelectField
                    label="Series"
                    options={options}
                    value={choice}
                    onChange={event => {
                        setChoice(event.target.value);
                    }}
                />
                {choice === NEW_SERIES && (
                    <TextField
                        label="New series title"
                        maxLength={200}
                        value={title}
                        onChange={event => {
                            setTitle(event.target.value);
                        }}
                    />
                )}
                {failure !== null && (
                    <Banner tone="danger">
                        {errorMessage(failure, "The story could not be added to the series.")}
                    </Banner>
                )}
            </div>
        </Modal>
    );
}
