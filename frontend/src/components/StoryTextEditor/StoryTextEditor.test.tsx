import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { type ReactNode, useState } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { StoryTextEditor } from "./StoryTextEditor";

const LABEL = "Chapter text (required)";
const CHAPTER = { title: "The Stairs", notesBefore: "", notesAfter: "" };
const saved = vi.hoisted(() => ({ saveSettings: vi.fn() }));
const uploads = vi.hoisted(() => ({ mutateAsync: vi.fn() }));

vi.mock("../../hooks/mutations/profile", () => ({ useSaveSettings: () => ({ mutate: saved.saveSettings }) }));
vi.mock("../BookSpread/BookSpread", () => ({
    BookSpread: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}));
vi.mock("../BookSpread/MobileBookSpread", () => ({
    MobileBookSpread: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}));
vi.mock("../../hooks/mutations/works", () => ({
    useUploadStoryImage: () => ({ mutateAsync: uploads.mutateAsync, isPending: false }),
}));

const WAITING =
    '<p>Before</p><img data-picture-waiting="https://example.com/map.png" alt="Map"><p>Middle</p><img data-picture-waiting="" alt=""><p>After</p>';

beforeEach(() => {
    saved.saveSettings.mockReset();
    uploads.mutateAsync.mockReset();
});

function ChapterPage({ initial, onChange }: { initial: string; onChange: (html: string) => void }) {
    const [body, setBody] = useState(initial);

    return (
        <StoryTextEditor
            label={LABEL}
            content={body}
            chapter={CHAPTER}
            onChange={html => {
                setBody(html);
                onChange(html);
            }}
        />
    );
}

async function openMarkdown() {
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "Markdown" }));

    return { user, source: screen.getByRole<HTMLTextAreaElement>("textbox", { name: `${LABEL} in markdown` }) };
}

describe("StoryTextEditor", () => {
    it("shows the chapter as markdown and hands it back unchanged", async () => {
        // given
        const onChange = vi.fn();
        renderWithProviders(
            <StoryTextEditor
                label={LABEL}
                content="<p>Hello <strong>there</strong></p>"
                chapter={CHAPTER}
                onChange={onChange}
            />,
        );

        // when
        const { user, source } = await openMarkdown();

        // then
        expect(source.value).toBe("Hello **there**");

        // when
        await user.click(screen.getByRole("button", { name: "Rich text" }));

        // then
        expect(onChange).toHaveBeenLastCalledWith("<p>Hello <strong>there</strong></p>");
    });

    it("passes markdown edits on as the chapter's HTML once the writer leaves the box", async () => {
        // given
        const onChange = vi.fn();
        renderWithProviders(<StoryTextEditor label={LABEL} content="" chapter={CHAPTER} onChange={onChange} />);
        const { user, source } = await openMarkdown();

        // when
        await user.type(source, "## Arrival");
        await user.tab();

        // then
        expect(onChange).toHaveBeenLastCalledWith("<h2>Arrival</h2>");
    });

    it("makes the chosen words bold", async () => {
        // given
        renderWithProviders(
            <StoryTextEditor label={LABEL} content="<p>a big day</p>" chapter={CHAPTER} onChange={vi.fn()} />,
        );
        const { user, source } = await openMarkdown();
        source.setSelectionRange(2, 5);

        // when
        await user.click(screen.getByRole("button", { name: "Bold" }));

        // then
        expect(source.value).toBe("a **big** day");
    });

    it("opens in the writing mode the writer last used", async () => {
        // given
        const writer = makeSessionUser();
        writer.private.settings = { editor_mode: "markdown" };

        // when
        renderWithProviders(
            <StoryTextEditor
                label={LABEL}
                content="<p>Hello <strong>there</strong></p>"
                chapter={CHAPTER}
                onChange={vi.fn()}
            />,
            { user: writer },
        );

        // then
        const source = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: `${LABEL} in markdown` });
        expect(source.value).toBe("Hello **there**");
    });

    it("remembers the writing mode the writer picks", async () => {
        // given
        renderWithProviders(<StoryTextEditor label={LABEL} content="" chapter={CHAPTER} onChange={vi.fn()} />, {
            user: makeSessionUser(),
        });

        // when
        await openMarkdown();

        // then
        expect(saved.saveSettings).toHaveBeenCalledWith({ editor_mode: "markdown" });
    });

    it("lists the pictures waiting to be uploaded and checks one off when it is left out", async () => {
        // given
        const onChange = vi.fn();
        const user = userEvent.setup();
        renderWithProviders(<StoryTextEditor label={LABEL} content={WAITING} chapter={CHAPTER} onChange={onChange} />);
        const list = await screen.findByRole("region", { name: "Pictures to upload (2)" });

        // when
        await user.click(within(list).getAllByRole("button", { name: "Leave it out" })[0]);

        // then
        expect(within(list).getByText("Map")).toBeInTheDocument();
        expect(within(list).getByRole("link", { name: "See the original on example.com" })).toHaveAttribute(
            "href",
            "https://example.com/map.png",
        );
        expect(onChange).toHaveBeenLastCalledWith(
            '<p>Before</p><p>Middle</p><img data-picture-waiting="" alt=""><p>After</p>',
        );
    });

    it("puts an uploaded picture where the waiting one was", async () => {
        // given
        const onChange = vi.fn();
        const user = userEvent.setup();
        uploads.mutateAsync.mockResolvedValue({ image_url: "/uploads/story-images/map_1.webp" });
        const { container } = renderWithProviders(<ChapterPage initial={WAITING} onChange={onChange} />);
        const list = await screen.findByRole("region", { name: "Pictures to upload (2)" });

        // when
        await user.click(within(list).getAllByRole("button", { name: "Upload" })[0]);
        const picker = container.querySelector<HTMLInputElement>("section input[type=file]");
        if (picker === null) {
            throw new Error("the picture picker is missing");
        }
        await user.upload(picker, new File(["png"], "map.png", { type: "image/png" }));

        // then
        await vi.waitFor(() => {
            expect(onChange).toHaveBeenLastCalledWith(
                '<p>Before</p><img src="/uploads/story-images/map_1.webp" alt="Map"><p>Middle</p><img data-picture-waiting="" alt=""><p>After</p>',
            );
        });
    });

    it("keeps writing typed while a picture uploads, even through a preview", async () => {
        // given a writer in markdown with an upload that has not finished
        const writer = makeSessionUser();
        writer.private.settings = { editor_mode: "markdown" };
        let finish: (value: { image_url: string }) => void = () => undefined;
        uploads.mutateAsync.mockReturnValue(
            new Promise(resolve => {
                finish = resolve;
            }),
        );
        const onChange = vi.fn();
        const user = userEvent.setup();
        const { container } = renderWithProviders(<ChapterPage initial="<p>Start</p>" onChange={onChange} />, {
            user: writer,
        });
        const source = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: `${LABEL} in markdown` });
        source.setSelectionRange(source.value.length, source.value.length);
        const picker = container.querySelector<HTMLInputElement>('[role="toolbar"] input[type=file]');
        if (picker === null) {
            throw new Error("the picture picker is missing");
        }

        // when the writer keeps typing and looks at the preview before the upload ends
        await user.upload(picker, new File(["png"], "lamp.png", { type: "image/png" }));
        await user.type(source, "{End}\n\nMore words");
        await user.click(screen.getByRole("button", { name: "Preview" }));
        finish({ image_url: "/uploads/story-images/lamp_1.webp" });
        await user.click(await screen.findByRole("button", { name: "Write" }));

        // then
        const after = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: `${LABEL} in markdown` });
        await vi.waitFor(() => {
            expect(after.value).toBe("Start\n\n![](/uploads/story-images/lamp_1.webp)\n\nMore words");
        });
    });

    it("shows the chapter set out on pages as the reader shows it", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(
            <StoryTextEditor
                label={LABEL}
                content="<p>Hello <em>you</em></p>"
                chapter={{ title: "The Stairs", notesBefore: "Written for a prompt.", notesAfter: "" }}
                onChange={vi.fn()}
            />,
        );

        // when
        await user.click(await screen.findByRole("button", { name: "Preview as pages" }));

        // then
        const preview = screen.getByRole("dialog", { name: "Preview as pages" });
        expect(within(preview).getByRole("heading", { name: "The Stairs" })).toBeInTheDocument();
        expect(within(preview).getByRole("complementary", { name: "Chapter notes" })).toHaveTextContent(
            "Written for a prompt.",
        );
        expect(within(preview).getByText("you").tagName).toBe("EM");

        // when
        await user.click(within(preview).getByRole("button", { name: "Close" }));

        // then
        expect(screen.queryByRole("dialog", { name: "Preview as pages" })).not.toBeInTheDocument();
    });

    it("shows a preview of the markdown as readers will see it", async () => {
        // given
        renderWithProviders(
            <StoryTextEditor label={LABEL} content="<p>Hello <em>you</em></p>" chapter={CHAPTER} onChange={vi.fn()} />,
        );
        const { user } = await openMarkdown();

        // when
        await user.click(screen.getByRole("button", { name: "Preview" }));

        // then
        expect(screen.getByText("you").tagName).toBe("EM");
        expect(screen.queryByRole("textbox", { name: `${LABEL} in markdown` })).not.toBeInTheDocument();
    });
});
