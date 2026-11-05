import { profileHref } from "../../domain/profile";
import { authorName } from "../../domain/works";
import type { UserResponse } from "../../types/api";
import { TextLink } from "../TextLink/TextLink";

export type AuthorLinkProps = {
    author: Pick<UserResponse, "username" | "display_name">;
};

export function AuthorLink({ author }: AuthorLinkProps) {
    return (
        <TextLink to={profileHref(author.username)}>
            <span dir="auto">{authorName(author)}</span>
        </TextLink>
    );
}
