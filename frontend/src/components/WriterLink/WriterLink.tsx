import { ANONYMOUS_WRITER } from "../../domain/works";
import type { UserResponse } from "../../types/api";
import { AuthorLink } from "../AuthorLink/AuthorLink";
import styles from "./WriterLink.module.css";

export type WriterLinkProps = {
    story: { author?: Pick<UserResponse, "username" | "display_name">; anonymous: boolean };
};

export function WriterLink({ story }: WriterLinkProps) {
    if (story.author === undefined) {
        return <span>{ANONYMOUS_WRITER}</span>;
    }

    return (
        <>
            <AuthorLink author={story.author} />
            {story.anonymous && <span className={styles.note}> (posted anonymously)</span>}
        </>
    );
}
