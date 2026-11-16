import Image from "@tiptap/extension-image";
import { MarkdownManager } from "@tiptap/markdown";
import { Fragment, Node } from "@tiptap/pm/model";
import { Node as ExtensionNode, generateJSON, getHTMLFromFragment, getSchema, type JSONContent } from "@tiptap/react";
import {
    escapeAttribute,
    isStoryPicture,
    STORY_PICTURE_PREFIX,
    WAITING_PICTURE_ATTR,
    webAddress,
} from "../../domain/storyPictures";
import { HEADING_LEVELS, richTextExtensions } from "../RichTextEditor/extensions";

export type Alignment = "center" | "right";

export type HtmlImportCheck = {
    unsupported: string[];
    outsidePictures: number;
};

const DOCUMENT_TAGS = new Set(["html", "head", "body"]);

const HEADING_TAGS = "h1, h2, h3, h4, h5, h6";
const LOWER_THAN_STORY_PICTURES = 40;

const StoryImage = Image.extend({
    parseHTML() {
        return [{ tag: `img[src^="${STORY_PICTURE_PREFIX}"]` }];
    },
    addInputRules() {
        return [];
    },
}).configure({ resize: { enabled: true, alwaysPreserveAspectRatio: true } });

function waitingPictureLabel(alt: string): string {
    return alt === "" ? "Picture to upload" : `Picture to upload: ${alt}`;
}

const WaitingPictureNode = ExtensionNode.create({
    name: "waitingPicture",
    group: "block",
    atom: true,
    draggable: true,
    addAttributes() {
        return {
            source: {
                default: "",
                parseHTML: element =>
                    element.getAttribute(WAITING_PICTURE_ATTR) ?? webAddress(element.getAttribute("src") ?? ""),
                renderHTML: attributes => ({ [WAITING_PICTURE_ATTR]: String(attributes.source ?? "") }),
            },
            alt: {
                default: "",
                parseHTML: element => element.getAttribute("alt") ?? "",
                renderHTML: attributes => ({ alt: String(attributes.alt ?? "") }),
            },
        };
    },
    parseHTML() {
        return [{ tag: `img[${WAITING_PICTURE_ATTR}]` }, { tag: "img[src]", priority: LOWER_THAN_STORY_PICTURES }];
    },
    renderHTML({ HTMLAttributes }) {
        return ["img", HTMLAttributes];
    },
    renderMarkdown: node =>
        `<img ${WAITING_PICTURE_ATTR}="${escapeAttribute(String(node.attrs?.source ?? ""))}" alt="${escapeAttribute(String(node.attrs?.alt ?? ""))}">`,
    addNodeView() {
        return ({ node }) => {
            const dom = document.createElement("div");
            dom.setAttribute("data-waiting-picture", "");
            dom.contentEditable = "false";
            dom.textContent = waitingPictureLabel(String(node.attrs.alt ?? ""));

            return { dom };
        };
    },
});

export const storyExtensions = [...richTextExtensions, StoryImage, WaitingPictureNode];

const schema = getSchema(storyExtensions);
const markdown = new MarkdownManager({ extensions: storyExtensions });

function blocksOf(doc: JSONContent): JSONContent[] {
    return doc.content ?? [];
}

function isColoured(node: JSONContent): boolean {
    const marked = (node.marks ?? []).some(
        mark => mark.type === "textStyle" && typeof mark.attrs?.color === "string" && mark.attrs.color !== "",
    );

    return marked || (node.content ?? []).some(isColoured);
}

function isAligned(node: JSONContent): boolean {
    const align: unknown = node.attrs?.textAlign;

    return (typeof align === "string" && align !== "") || (node.content ?? []).some(isAligned);
}

function isResized(node: JSONContent): boolean {
    return node.type === "image" && (node.attrs?.width != null || node.attrs?.height != null);
}

function needsHtml(block: JSONContent): boolean {
    return isAligned(block) || isColoured(block) || isResized(block);
}

function toHtml(nodes: JSONContent[]): string {
    return getHTMLFromFragment(Fragment.from(nodes.map(node => Node.fromJSON(schema, node))), schema);
}

function waitingInstead(node: JSONContent): JSONContent {
    const src = String(node.attrs?.src ?? "");
    if (node.type !== "image" || isStoryPicture(src)) {
        return { ...node, content: node.content?.map(waitingInstead) };
    }

    return { type: "waitingPicture", attrs: { source: webAddress(src), alt: String(node.attrs?.alt ?? "") } };
}

function parseMarkdown(source: string): JSONContent[] {
    return blocksOf(waitingInstead(markdown.parse(source)));
}

function nearestHeadingLevel(level: number): number {
    return Math.min(Math.max(level, Math.min(...HEADING_LEVELS)), Math.max(...HEADING_LEVELS));
}

export function htmlToMarkdown(html: string): string {
    const blocks = blocksOf(generateJSON(html, storyExtensions));
    const marker = `ffmhtmlblock${crypto.randomUUID().replaceAll("-", "")}`;
    const kept = new Map<string, string>();

    const placeholders = blocks.map(block => {
        if (!needsHtml(block)) {
            return block;
        }

        const key = `${marker}n${kept.size}x`;
        kept.set(key, toHtml([block]));

        return { type: "paragraph", content: [{ type: "text", text: key }] };
    });

    let written = markdown.serialize({ type: "doc", content: placeholders });
    for (const [key, blockHtml] of kept) {
        written = written.replace(key, () => blockHtml);
    }

    return written;
}

export function markdownToHtml(source: string): string {
    return toHtml(parseMarkdown(source));
}

export function alignedHtml(source: string, align: Alignment): string {
    return parseMarkdown(source)
        .map(block =>
            block.type === "paragraph" || block.type === "heading"
                ? { ...block, attrs: { ...block.attrs, textAlign: align } }
                : block,
        )
        .map(block => toHtml([block]))
        .join("\n\n");
}

export function colouredHtml(source: string, colour: string): string {
    return source
        .split("\n")
        .map(line => {
            const blocks = parseMarkdown(line);
            if (blocks.length !== 1 || blocks[0].type !== "paragraph") {
                return line;
            }

            return `<span style="color: ${colour}">${toHtml(blocks[0].content ?? [])}</span>`;
        })
        .join("\n");
}

function knownTags(): Set<string> {
    const tags = new Set<string>();
    const specs = [
        ...Object.values(schema.nodes).map(type => type.spec),
        ...Object.values(schema.marks).map(type => type.spec),
    ];

    for (const spec of specs) {
        for (const rule of spec.parseDOM ?? []) {
            const tag = "tag" in rule && typeof rule.tag === "string" ? /^[a-z][\w-]*/i.exec(rule.tag) : null;
            if (tag !== null) {
                tags.add(tag[0].toLowerCase());
            }
        }
    }

    return tags;
}

export function checkHtmlImport(html: string): HtmlImportCheck {
    const known = knownTags();
    const parsed = new DOMParser().parseFromString(html, "text/html");
    const unsupported = new Set<string>();
    let outsidePictures = 0;

    for (const element of parsed.documentElement.querySelectorAll("*")) {
        const tag = element.tagName.toLowerCase();
        if (tag === "img" && !isStoryPicture(element.getAttribute("src") ?? "")) {
            outsidePictures++;
        } else if (!DOCUMENT_TAGS.has(tag) && !known.has(tag) && !element.matches(HEADING_TAGS)) {
            unsupported.add(tag);
        }
    }

    return { unsupported: [...unsupported], outsidePictures };
}

export function importHtml(html: string): string {
    const parsed = new DOMParser().parseFromString(html, "text/html");

    for (const heading of parsed.body.querySelectorAll(HEADING_TAGS)) {
        const level = nearestHeadingLevel(Number(heading.tagName.slice(1)));
        const kept = parsed.createElement(`h${level}`);
        for (const attribute of heading.attributes) {
            kept.setAttribute(attribute.name, attribute.value);
        }
        kept.append(...heading.childNodes);
        heading.replaceWith(kept);
    }

    return htmlToMarkdown(parsed.body.innerHTML);
}
