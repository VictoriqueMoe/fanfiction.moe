import Color from "@tiptap/extension-color";
import TextAlign from "@tiptap/extension-text-align";
import { TextStyle } from "@tiptap/extension-text-style";
import StarterKit from "@tiptap/starter-kit";

export const HEADING_LEVELS: readonly (2 | 3)[] = [2, 3];

export const richTextExtensions = [
    StarterKit.configure({
        heading: { levels: [...HEADING_LEVELS] },
        link: {
            openOnClick: false,
            HTMLAttributes: { rel: "noopener noreferrer nofollow", target: "_blank" },
        },
    }),
    TextAlign.configure({ types: ["heading", "paragraph"] }),
    TextStyle,
    Color,
];
