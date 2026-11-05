import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextAreaField, TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { useUpdateUniverse } from "../../hooks/mutations/universes";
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
    const update = useUpdateUniverse();

    return (
        <PaperSheet labelledBy="universe-settings-title">
            <h2 id="universe-settings-title" className={styles.sheetTitle}>
                About this universe
            </h2>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    update.mutate(
                        { id: universe.id, input: { name, tagline, overview, is_open: open } },
                        { onSuccess: onSaved },
                    );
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
                <TextAreaField
                    label="Overview"
                    hint="What a newcomer should know first. Blank lines start new paragraphs."
                    rows={8}
                    maxLength={5000}
                    value={overview}
                    onChange={event => {
                        setOverview(event.target.value);
                    }}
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
                {update.error !== null && (
                    <Banner tone="danger">{errorMessage(update.error, "The universe could not be saved.")}</Banner>
                )}
                {saved && update.error === null && <p role="status">Saved.</p>}
                <div className={styles.actions}>
                    <Button type="submit" variant="primary" disabled={name.trim() === "" || update.isPending}>
                        Save
                    </Button>
                </div>
            </form>
        </PaperSheet>
    );
}
