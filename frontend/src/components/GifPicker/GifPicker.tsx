import { useState } from "react";
import { useAddGifFavourite, useRemoveGifFavourite } from "../../hooks/mutations/giphy";
import { useGifFavourites, useGifs } from "../../hooks/queries/giphy";
import type { Gif, GifFavourite } from "../../types/api";
import { errorStatus } from "../../utils/errorMessage";
import { Button } from "../Button/Button";
import { TextField } from "../FormField/controls";
import { Modal } from "../Modal/Modal";
import { ToggleGroup, type ToggleOption } from "../ToggleGroup/ToggleGroup";
import styles from "./GifPicker.module.css";

export type GifPickerProps = {
    onPick: (url: string) => void;
    onClose: () => void;
};

type Shelf = "find" | "favourites";

const SHELVES: readonly ToggleOption<Shelf>[] = [
    { value: "find", label: "Find" },
    { value: "favourites", label: "Favourites" },
];

function asFavourite(gif: Gif): GifFavourite | null {
    const full = gif.images.downsized ?? gif.images.original;
    const preview = gif.images.fixed_width ?? full;
    if (full === undefined || preview === undefined) {
        return null;
    }

    return {
        giphy_id: gif.id,
        url: full.url,
        title: gif.title,
        preview_url: preview.url,
        width: Number(preview.width),
        height: Number(preview.height),
    };
}

export function GifPicker({ onPick, onClose }: GifPickerProps) {
    const [shelf, setShelf] = useState<Shelf>("find");
    const [query, setQuery] = useState("");
    const found = useGifs(query, shelf === "find");
    const { favourites } = useGifFavourites(true);
    const addFavourite = useAddGifFavourite();
    const removeFavourite = useRemoveGifFavourite();
    const favouriteIds = new Set(favourites.map(favourite => favourite.giphy_id));
    const shown = shelf === "favourites" ? favourites : found.gifs.flatMap(gif => asFavourite(gif) ?? []);
    const notConfigured = errorStatus(found.error) === 404;

    return (
        <Modal isOpen title="Add a GIF" onClose={onClose}>
            <div className={styles.picker}>
                <div className={styles.tools}>
                    <ToggleGroup label="Which GIFs" options={SHELVES} value={shelf} onChange={setShelf} />
                    {shelf === "find" && (
                        <TextField
                            label="Search GIFs"
                            labelHidden
                            type="search"
                            placeholder="Search GIFs, or leave empty for trending"
                            value={query}
                            onChange={event => {
                                setQuery(event.target.value);
                            }}
                        />
                    )}
                </div>
                {shelf === "find" && notConfigured && (
                    <p className={styles.note}>GIF search is not set up on this site yet.</p>
                )}
                {shelf === "find" && found.error !== null && !notConfigured && (
                    <p className={styles.note}>GIFs could not be loaded. Try again in a moment.</p>
                )}
                {shelf === "favourites" && favourites.length === 0 && (
                    <p className={styles.note}>Star a GIF to keep it here.</p>
                )}
                {shown.length > 0 && (
                    <ul className={styles.grid}>
                        {shown.map(gif => {
                            const starred = favouriteIds.has(gif.giphy_id);

                            return (
                                <li key={gif.giphy_id} className={styles.cell}>
                                    <span className={styles.tile}>
                                        <Button
                                            variant="ghost"
                                            aria-label={gif.title === "" ? "Use this GIF" : `Use ${gif.title}`}
                                            onClick={() => {
                                                onPick(gif.url);
                                            }}
                                        >
                                            <img src={gif.preview_url} alt="" loading="lazy" />
                                        </Button>
                                    </span>
                                    <span className={styles.star}>
                                        <Button
                                            size="small"
                                            variant="ghost"
                                            aria-pressed={starred}
                                            aria-label={starred ? "Remove from favourites" : "Add to favourites"}
                                            onClick={() => {
                                                if (starred) {
                                                    removeFavourite.mutate(gif.giphy_id);
                                                    return;
                                                }

                                                addFavourite.mutate(gif);
                                            }}
                                        >
                                            {starred ? "★" : "☆"}
                                        </Button>
                                    </span>
                                </li>
                            );
                        })}
                    </ul>
                )}
                <p className={styles.credit}>GIFs from GIPHY</p>
            </div>
        </Modal>
    );
}
