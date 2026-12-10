import DOMPurify from "dompurify";
import { type BodySegment, bodySegments, previewLinks } from "./commentBody";

export const SIMPLE_TEXT_TAGS: readonly string[] = [
    "p",
    "br",
    "strong",
    "em",
    "s",
    "blockquote",
    "ul",
    "ol",
    "li",
    "a",
];

const SAFE_LINK = /^(https?:|mailto:)/i;

const WORD_BREAKS = new Set(["p", "br", "blockquote", "ul", "ol", "li"]);

export function simpleTextFragment(html: string): DocumentFragment {
    return (
        DOMPurify.sanitize(html, {
            ALLOWED_TAGS: [...SIMPLE_TEXT_TAGS],
            ALLOWED_ATTR: ["href"],
            RETURN_DOM_FRAGMENT: true,
        }) ?? document.createDocumentFragment()
    );
}

export function safeLink(href: string | null): string | null {
    return href !== null && SAFE_LINK.test(href) ? href : null;
}

export function simpleTextLinks(html: string): string[] {
    const fragment = simpleTextFragment(html);
    const walker = document.createTreeWalker(fragment, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
    const segments: BodySegment[] = [];

    for (let node = walker.nextNode(); node !== null; node = walker.nextNode()) {
        if (node instanceof HTMLAnchorElement) {
            segments.push(...bodySegments(safeLink(node.getAttribute("href")) ?? ""));
            continue;
        }

        if (node.nodeType === Node.TEXT_NODE && !node.parentElement?.closest("a")) {
            segments.push(...bodySegments(node.textContent ?? ""));
        }
    }

    return previewLinks(segments);
}

function collectWords(node: Node, words: string[]) {
    for (const child of node.childNodes) {
        if (child.nodeType === Node.TEXT_NODE) {
            words.push(child.textContent ?? "");
            continue;
        }

        if (child instanceof Element && WORD_BREAKS.has(child.tagName.toLowerCase())) {
            words.push(" ");
        }

        collectWords(child, words);
    }
}

export function simpleTextWords(html: string): string {
    const words: string[] = [];
    collectWords(simpleTextFragment(html), words);

    return words.join("").replace(/\s+/g, " ").trim();
}
