import { Navigate, useLocation, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { chapterHref } from "../../domain/works";
import { useChapterPlace } from "../../hooks/queries/works";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";

export function ChapterLinkPage() {
    const { chapterId = "" } = useParams();
    const { hash } = useLocation();
    const { place, error } = useChapterPlace(chapterId);

    if (errorStatus(error) === 404) {
        return <NotFoundPage />;
    }

    if (place !== null) {
        return <Navigate to={`${chapterHref(place.fanfic_id, place.chapter_number)}${hash}`} replace />;
    }

    if (error !== null) {
        return <Banner tone="danger">{errorMessage(error, "The chapter could not be found.")}</Banner>;
    }

    return <p role="status">Finding the chapter…</p>;
}
