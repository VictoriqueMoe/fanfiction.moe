import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";

process.chdir(join(import.meta.dirname, ".."));

const CHECKED = /\.(css|go|html|json|md|mjs|sh|sql|tmpl|tsx?|webmanifest|ya?ml)$/;
const LOCK_FILE = /(^|\/)package-lock\.json$/;
const WORD_LIST = "scripts/check-spelling.mjs";
const GENERATED = /^(\/\/|--) Code generated .*DO NOT EDIT/m;

const OUR =
    /^((?:dis|mis|re|un)?(?:arm|behavi|col|endeav|fav|flav|harb|hon|hum|lab|neighb|od|rum|savi|vap))or(s|ed|er|ers|ing|ful|less|able|al|ite|ites|hood|hoods)?$/;
const ISE =
    /(?<!pr|se|ma|ba|(?<!empha|fanta|hypothe|synthe)s)([iy])z(e|ed|es|er|ers|ing|able|ation|ations)$/;

const WORDS = new Map([
    ["aluminum", "aluminium"],
    ["canceled", "cancelled"],
    ["canceling", "cancelling"],
    ["catalog", "catalogue"],
    ["cataloged", "catalogued"],
    ["catalogs", "catalogues"],
    ["center", "centre"],
    ["centered", "centred"],
    ["centering", "centring"],
    ["centers", "centres"],
    ["cozy", "cosy"],
    ["defense", "defence"],
    ["enroll", "enrol"],
    ["enrollment", "enrolment"],
    ["enrolls", "enrols"],
    ["fulfill", "fulfil"],
    ["fulfillment", "fulfilment"],
    ["fulfills", "fulfils"],
    ["gray", "grey"],
    ["grays", "greys"],
    ["grayscale", "greyscale"],
    ["jewelry", "jewellery"],
    ["labeled", "labelled"],
    ["labeling", "labelling"],
    ["maneuver", "manoeuvre"],
    ["modeled", "modelled"],
    ["modeling", "modelling"],
    ["mustache", "moustache"],
    ["offense", "offence"],
    ["pajamas", "pyjamas"],
    ["signaled", "signalled"],
    ["signaling", "signalling"],
    ["skeptic", "sceptic"],
    ["skeptical", "sceptical"],
    ["skillful", "skilful"],
    ["theater", "theatre"],
    ["theaters", "theatres"],
    ["traveled", "travelled"],
    ["traveler", "traveller"],
    ["travelers", "travellers"],
    ["traveling", "travelling"],
]);

const OUTSIDE_NAMES = new Set([
    "HostAuthorization",
    "MATERIALIZED",
    "TestHostAuthorization",
    "background_color",
    "extension-color",
    "hostauthorization",
    "prefers-color-scheme",
    "preserve-manual-memoization",
    "theme-color",
    "theme_color",
]);

const OUTSIDE_WORDS = {
    "frontend/src/components/RichTextEditor/extensions.ts": ["Color"],
    "frontend/src/pages/profile/ArrangedStories.tsx": ["canceled"],
    "internal/controllers/utils/response.go": ["Unauthorized"],
    "internal/db/migrations/": ["normalize"],
    "internal/email/service_test.go": ["Authorization", "gray-wolf"],
    "internal/external/": ["Normalized", "normalized", "optimizer"],
    "internal/httpclient/": ["Authorization"],
    "internal/media/embed.go": ["tokenizer"],
    "scripts/check-links.mjs": ["normalize"],
};

const CSS_NAME = /(?:--|\.)[a-z][\w-]*/gi;
const CSS_DECLARATION = /[a-z-]+:\s[^;{}]*;|"?\b(?:[a-z]+-)*color"?:\s/g;
const HOLDS_CSS = /\.(go|html|tmpl)$/;
const MEMBER = /[\w$]*\??\.[a-z_$][\w$]*/gi;
const HTML_ATTRIBUTE = /\b(?:align|color|style)=(["']).*?\1/g;
const CSS_KEYWORD = /(["'])(?:center|color|image\/color)\1/g;

const NAME = /[a-z_$][\w$-]*/gi;
const WORD = /[A-Z]+(?![a-z])|[A-Z]?[a-z]+/g;

function listFiles() {
    const out = execFileSync("git", ["ls-files", "--cached", "--others", "--exclude-standard", "-z"], {
        encoding: "utf8",
    });

    return out
        .split("\0")
        .filter((p) => CHECKED.test(p))
        .filter((p) => !LOCK_FILE.test(p) && p !== WORD_LIST)
        .filter((p) => existsSync(p))
        .filter((p) => !GENERATED.test(readFileSync(p, "utf8").slice(0, 500)));
}

function ukSpelling(word) {
    const known = WORDS.get(word);

    if (known) {
        return known;
    }

    return word.replace(OUR, "$1our$2").replace(ISE, "$1s$2");
}

function ownText(file, line) {
    if (file.endsWith(".css")) {
        return (line.match(CSS_NAME) ?? []).join(" ");
    }

    const text = HOLDS_CSS.test(file) ? line.replace(CSS_DECLARATION, " ") : line;

    return text.replace(HTML_ATTRIBUTE, " ").replace(CSS_KEYWORD, " ").replace(MEMBER, " ");
}

function check(files) {
    const failures = [];

    for (const file of files) {
        const lines = readFileSync(file, "utf8").split(/\r?\n/);
        const outsideWords = Object.entries(OUTSIDE_WORDS)
            .filter(([place]) => file.startsWith(place))
            .flatMap(([, words]) => words);

        for (const [index, line] of lines.entries()) {
            for (const [name] of ownText(file, line).matchAll(NAME)) {
                if (OUTSIDE_NAMES.has(name) || outsideWords.includes(name)) {
                    continue;
                }

                for (const [part] of name.matchAll(WORD)) {
                    const word = part.toLowerCase();
                    const uk = ukSpelling(word);

                    if (uk !== word) {
                        failures.push(`${file}:${index + 1}  ${name}  use "${uk}", not "${word}"`);
                    }
                }
            }
        }
    }

    return failures;
}

const files = listFiles();
const failures = check(files);

if (failures.length > 0) {
    console.error(`US spellings (${failures.length}):\n`);
    for (const failure of failures) {
        console.error(`  ${failure}`);
    }
    console.error("\nIf CSS, a library or an API chose the name, add it to OUTSIDE_NAMES in scripts/check-spelling.mjs,");
    console.error("or to OUTSIDE_WORDS with the file it is in if it is an ordinary word.");
    process.exit(1);
}

console.log(`No US spellings across ${files.length} files.`);
