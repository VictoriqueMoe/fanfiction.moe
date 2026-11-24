import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { CoverPicker } from "../../components/CoverPicker/CoverPicker";
import { TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { applyCover, type CoverChoice } from "../../domain/posting";
import { useRemoveUniverseCover, useUpdateUniverse, useUploadUniverseCover } from "../../hooks/mutations/universes";
import type { Category } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./UniversePage.module.css";

export type UniverseSettingsFormProps = {
    universe: Category;
    saved: boolean;
    onSaved: () => void;
};

export function UniverseSettingsForm({ universe, saved, onSaved }: UniverseSettingsFormProps) {
    const [name, setName] = useState(universe.name);
    const [tagline, setTagline] = useState(universe.tagline ?? "");
    const [overview, setOverview] = useState(universe.overview ?? "");
    const [open, setOpen] = useState(universe.is_open);
    const [cover, setCover] = useState<CoverChoice>({ kind: "keep" });
    const [caption, setCaption] = useState(universe.cover_caption ?? "");
    const [coverError, setCoverError] = useState<unknown>(null);
    const update = useUpdateUniverse();
    const uploadCover = useUploadUniverseCover();
    const removeCover = useRemoveUniverseCover();
    const saving = update.isPending || uploadCover.isPending || removeCover.isPending;

    return (
        <PaperSheet labelledBy="universe-settings-title">
            <h2 id="universe-settings-title" className={styles.sheetTitle}>
                About this universe
            </h2>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    setCoverError(null);
                    applyCover(
                        cover,
                        file => uploadCover.mutateAsync({ universeId: universe.id, file }),
                        () => removeCover.mutateAsync(universe.id),
                    )
                        .then(() => {
                            setCover({ kind: "keep" });
                            update.mutate(
                                {
                                    id: universe.id,
                                    input: { name, tagline, overview, cover_caption: caption, is_open: open },
                                },
                                { onSuccess: onSaved },
                            );
                        })
                        .catch((error: unknown) => {
                            setCoverError(error);
                        });
                }}
            >
                <TextField
                    label="Name"
                    maxLength={100}
                    value={name}
                    onChange={event => {
                        setName(event.target.value);
                    }}
                />
                <TextField
                    label="Tagline (optional)"
                    hint="One line under the name."
                    maxLength={200}
                    value={tagline}
                    onChange={event => {
                        setTagline(event.target.value);
                    }}
                />
                <SimpleTextEditor
                    label="Overview"
                    hint="What a newcomer should know first."
                    rows={8}
                    maxLength={5000}
                    value={overview}
                    onChange={setOverview}
                />
                <Choice
                    type="checkbox"
                    label="Other writers can set stories here and use its characters"
                    hint="Turning this off stops new stories from other writers. Stories already here stay."
                    checked={open}
                    onChange={event => {
                        setOpen(event.target.checked);
                    }}
                />
                <CoverPicker
                    current={universe.cover_image_url ?? null}
                    value={cover}
                    onChange={setCover}
                    caption={caption}
                    onCaptionChange={setCaption}
                    when="when you save the universe"
                />
                {update.error !== null && (
                    <Banner tone="danger">{errorMessage(update.error, "The universe could not be saved.")}</Banner>
                )}
                {coverError !== null && (
                    <Banner tone="danger">
                        {errorMessage(coverError, "The cover could not be saved.")} Nothing else was changed.
                    </Banner>
                )}
                {saved && update.error === null && coverError === null && <p role="status">Saved.</p>}
                <div className={styles.actions}>
                    <Button type="submit" variant="primary" disabled={name.trim() === "" || saving}>
                        Save
                    </Button>
                </div>
            </form>
        </PaperSheet>
    );
}
