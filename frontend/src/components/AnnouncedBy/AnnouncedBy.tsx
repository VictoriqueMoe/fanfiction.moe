import type { Announcement } from "../../types/api";
import { AuthorLink } from "../AuthorLink/AuthorLink";

export type AnnouncedByProps = {
    author: Announcement["author"];
};

export function AnnouncedBy({ author }: AnnouncedByProps) {
    return author === null ? <>A former member of staff</> : <AuthorLink author={author} />;
}
