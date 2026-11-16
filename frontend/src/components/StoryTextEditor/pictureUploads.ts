import type { Editor } from "@tiptap/react";
import type { PictureReplacement } from "../../domain/storyPictures";

type TextRange = {
    from: number;
    to: number;
};

export function uploadToken(): string {
    return `(Uploading picture ${crypto.randomUUID().slice(0, 8)}…)`;
}

export function hasPastedText(clipboard: DataTransfer | null): boolean {
    return (clipboard?.getData("text/plain") ?? "").trim() !== "";
}

export function insertUploadTokens(editor: Editor, tokens: readonly string[], position?: number): void {
    const paragraphs = tokens.map(text => ({ type: "paragraph", content: [{ type: "text", text }] }));
    if (position === undefined) {
        editor.chain().focus().insertContent(paragraphs).run();
    } else {
        editor.chain().insertContentAt(position, paragraphs).run();
    }
}

export function replaceUploadToken(editor: Editor, token: string, picture: PictureReplacement | null): boolean {
    const found: TextRange[] = [];
    editor.state.doc.descendants((node, position) => {
        if (found.length > 0) {
            return false;
        }

        const at = node.isText ? (node.text ?? "").indexOf(token) : -1;
        if (at >= 0) {
            found.push({ from: position + at, to: position + at + token.length });
        }

        return true;
    });

    const range = found.at(0);
    if (range === undefined) {
        return false;
    }

    const transaction = editor.state.tr;
    if (picture === null) {
        transaction.delete(range.from, range.to);
    } else {
        transaction.replaceRangeWith(
            range.from,
            range.to,
            editor.schema.nodes.image.create({ src: picture.src, alt: picture.alt }),
        );
    }
    editor.view.dispatch(transaction);

    return true;
}
