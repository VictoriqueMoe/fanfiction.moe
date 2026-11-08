import about from "../../content/legal/about.md?raw";
import contentPolicy from "../../content/legal/content-policy.md?raw";
import help from "../../content/legal/help.md?raw";
import privacy from "../../content/legal/privacy.md?raw";
import terms from "../../content/legal/terms.md?raw";

export type LegalSlug = "about" | "help" | "terms" | "privacy" | "content-policy";

export type LegalDocument = {
    slug: LegalSlug;
    title: string;
    source: string;
};

export const LEGAL_DOCUMENTS: readonly LegalDocument[] = [
    { slug: "about", title: "About fanfiction.moe", source: about },
    { slug: "help", title: "Help", source: help },
    { slug: "terms", title: "Terms of use", source: terms },
    { slug: "privacy", title: "Privacy notice", source: privacy },
    { slug: "content-policy", title: "Content policy", source: contentPolicy },
];
