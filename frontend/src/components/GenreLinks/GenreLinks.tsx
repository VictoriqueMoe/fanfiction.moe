import { Fragment } from "react";
import { Link } from "react-router";
import { genreHref } from "../../domain/works";

export type GenreLinksProps = {
    genres: readonly string[];
};

export function GenreLinks({ genres }: GenreLinksProps) {
    return genres.map((genre, index) => (
        <Fragment key={genre}>
            {index > 0 && ", "}
            <Link to={genreHref(genre)}>{genre}</Link>
        </Fragment>
    ));
}
