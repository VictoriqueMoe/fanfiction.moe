import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { useAddGenre } from "../../hooks/mutations/works";
import { useGenres } from "../../hooks/queries/works";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

export function AdminGenresPage() {
    usePageTitle("Back office: Genres");
    const { genres, loading, error } = useGenres();
    const add = useAddGenre();
    const [name, setName] = useState("");
    const [added, setAdded] = useState<string | null>(null);

    return (
        <section className={styles.section} aria-labelledby="genres-title">
            <h2 id="genres-title">Genres</h2>
            <p className={styles.muted}>
                Authors tick every genre that fits their story, and readers filter by them. The site starts with a
                default set; anything added here shows in the story form and the filters straight away.
            </p>
            <form
                className={styles.addRow}
                onSubmit={event => {
                    event.preventDefault();
                    const genre = name.trim();
                    add.mutate(genre, {
                        onSuccess: () => {
                            setAdded(genre);
                            setName("");
                        },
                    });
                }}
            >
                <TextField
                    label="New genre"
                    hint="Up to 30 characters. A name that differs only in capitals counts as the same genre."
                    value={name}
                    maxLength={30}
                    onChange={event => {
                        setName(event.target.value);
                        setAdded(null);
                    }}
                />
                <Button type="submit" variant="primary" disabled={name.trim() === "" || add.isPending}>
                    Add genre
                </Button>
            </form>
            {add.error !== null && (
                <Banner tone="danger" takeFocus>
                    {errorMessage(add.error, "The genre could not be added.")}
                </Banner>
            )}
            {added !== null && add.error === null && <Banner tone="success">Added “{added}”.</Banner>}
            {error !== null && <Banner tone="danger">{errorMessage(error, "The genres could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading genres…</p>}
            {genres.length > 0 && (
                <ul className={styles.genreList} aria-label="Genres authors can choose">
                    {genres.map(genre => (
                        <li key={genre}>{genre}</li>
                    ))}
                </ul>
            )}
        </section>
    );
}
