import { bodySegments } from "../../domain/commentBody";

export type CoverCaptionProps = {
    caption: string | undefined;
    title: string;
};

export function CoverCaption({ caption, title }: CoverCaptionProps) {
    if (caption === undefined || caption === "") {
        return title;
    }

    return bodySegments(caption).map((segment, position) => {
        if (segment.kind === "text") {
            return segment.text;
        }

        if (segment.kind === "mention") {
            return `@${segment.username}`;
        }

        return (
            <a key={position} href={segment.url} target="_blank" rel="noopener noreferrer nofollow ugc">
                {segment.url}
            </a>
        );
    });
}
