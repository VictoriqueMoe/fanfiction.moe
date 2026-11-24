import { createElement, type ReactNode, type Ref, useMemo } from "react";
import { bodySegments } from "../../domain/commentBody";
import { safeLink, simpleTextFragment } from "../../domain/simpleText";
import { AuthorLink } from "../AuthorLink/AuthorLink";
import styles from "./SimpleText.module.css";

export type SimpleTextProps = {
    html: string;
    className?: string;
    ref?: Ref<HTMLDivElement>;
};

const BLOCKS = new Set(["p", "strong", "em", "s", "blockquote", "ul", "ol", "li"]);

function renderText(text: string, key: string): ReactNode[] {
    return bodySegments(text).map((segment, position) => {
        const id = `${key}.${position}`;

        if (segment.kind === "text") {
            return segment.text;
        }

        if (segment.kind === "mention") {
            return (
                <span key={id} className={styles.mention}>
                    @<AuthorLink author={{ username: segment.username, display_name: "" }} />
                </span>
            );
        }

        if (segment.kind === "gif") {
            return <img key={id} src={segment.url} alt="GIF" loading="lazy" className={styles.gif} />;
        }

        return (
            <a key={id} href={segment.url} target="_blank" rel="noopener noreferrer nofollow ugc">
                {segment.url}
            </a>
        );
    });
}

function renderNodes(nodes: NodeListOf<ChildNode>, insideLink: boolean, key: string): ReactNode[] {
    const out: ReactNode[] = [];

    for (const [position, node] of [...nodes].entries()) {
        const id = `${key}.${position}`;

        if (node.nodeType === Node.TEXT_NODE) {
            const text = node.textContent ?? "";
            out.push(...(insideLink ? [text] : renderText(text, id)));
            continue;
        }

        if (!(node instanceof Element)) {
            continue;
        }

        const tag = node.tagName.toLowerCase();
        if (tag === "br") {
            out.push(<br key={id} />);
            continue;
        }

        if (tag === "a") {
            const href = safeLink(node.getAttribute("href"));
            const children = renderNodes(node.childNodes, true, id);
            out.push(
                href === null ? (
                    <span key={id}>{children}</span>
                ) : (
                    <a key={id} href={href} target="_blank" rel="noopener noreferrer nofollow ugc">
                        {children}
                    </a>
                ),
            );
            continue;
        }

        const children = renderNodes(node.childNodes, insideLink, id);
        out.push(BLOCKS.has(tag) ? createElement(tag, { key: id }, children) : <span key={id}>{children}</span>);
    }

    return out;
}

export function SimpleText({ html, className, ref }: SimpleTextProps) {
    const content = useMemo(() => renderNodes(simpleTextFragment(html).childNodes, false, "t"), [html]);

    return (
        <div ref={ref} className={[styles.text, className].filter(Boolean).join(" ")} dir="auto">
            {content}
        </div>
    );
}
