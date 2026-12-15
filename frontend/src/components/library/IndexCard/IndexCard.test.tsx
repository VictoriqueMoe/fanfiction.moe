import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../../test-utils/fixtures";
import { renderWithProviders } from "../../../test-utils/render";
import { IndexCard } from "./IndexCard";

const overflow = vi.hoisted(() => ({ useOverflowing: vi.fn() }));
const rows = vi.hoisted(() => ({ useRowOverflow: vi.fn() }));

vi.mock("../../../hooks/useOverflowing", () => overflow);
vi.mock("../../../hooks/useRowOverflow", () => rows);
vi.mock("../../../hooks/queries/works", () => ({
    useLanguages: () => ({ languages: [{ code: "ru", name: "Russian" }] }),
}));

const NOW = new Date("2026-11-10T12:00:00Z");

const LONG_SUMMARY =
    "Rubicon 3 was meant to be a simple job. Get in, figure out if the squad was alive or not, and get out.\n\nOf course, things couldn't go that simply.";

const CROSSOVER = makeWorkSummary({
    title: "Every Door at Once",
    categories: [
        { id: "bleach", name: "Bleach", kind: "media" },
        { id: "naruto", name: "Naruto", kind: "media" },
        { id: "trigun", name: "Trigun", kind: "media" },
    ],
    characters: [
        { id: "ichigo", name: "Ichigo Kurosaki", is_original: false, fan_made: false, category_id: null },
        { id: "naruto-u", name: "Naruto Uzumaki", is_original: false, fan_made: false, category_id: null },
        { id: "vash", name: "Vash the Stampede", is_original: false, fan_made: false, category_id: null },
    ],
});

beforeEach(() => {
    overflow.useOverflowing.mockReturnValue([{ current: null }, false]);
    rows.useRowOverflow.mockReturnValue([{ current: null }, { hidden: 0, height: null }]);
});

describe("IndexCard", () => {
    it("links each fandom to its page", () => {
        // given
        const work = makeWorkSummary({
            categories: [
                { id: "alien-stage", name: "Alien Stage", kind: "media" },
                { id: "station", name: "Station Nine", kind: "universe" },
            ],
        });

        // when
        renderWithProviders(<IndexCard work={work} now={NOW} />);

        // then
        expect(screen.getByRole("link", { name: "Alien Stage" })).toHaveAttribute("href", "/categories/alien-stage");
        expect(screen.getByRole("link", { name: "Station Nine" })).toHaveAttribute(
            "href",
            "/universes/station/stories",
        );
    });

    it("links each genre to the stories in that genre", () => {
        // given
        const work = makeWorkSummary({ genres: ["Romance", "Hurt/Comfort"] });

        // when
        renderWithProviders(<IndexCard work={work} now={NOW} />);

        // then
        expect(screen.getByRole("link", { name: "Romance" })).toHaveAttribute("href", "/search?genre=Romance");
        expect(screen.getByRole("link", { name: "Hurt/Comfort" })).toHaveAttribute(
            "href",
            "/search?genre=Hurt%2FComfort",
        );
    });

    it("marks original and fan-made characters on the card", () => {
        // given
        const work = makeWorkSummary({
            characters: [
                { id: "harry", name: "Harry Potter", is_original: false, fan_made: false, category_id: null },
                { id: "dracia", name: "Dracia Malfoy", is_original: false, fan_made: true, category_id: null },
                { id: "mira", name: "Mira Vale", is_original: true, fan_made: false, category_id: null },
            ],
        });

        // when
        renderWithProviders(<IndexCard work={work} now={NOW} />);

        // then
        expect(screen.getByRole("link", { name: "Harry Potter" }).parentElement).toHaveTextContent(/^Harry Potter$/);
        expect(screen.getByRole("link", { name: "Dracia Malfoy" }).parentElement).toHaveTextContent(
            "Dracia Malfoyfan-made",
        );
        expect(screen.getByRole("link", { name: "Mira Vale" }).parentElement).toHaveTextContent(/Mira ValeOC$/);
    });

    it("stamps a draft so its writer can tell it is not published", () => {
        // when
        renderWithProviders(
            <>
                <IndexCard
                    work={makeWorkSummary({ id: "draft", title: "Still tinkering", status: "draft" })}
                    now={NOW}
                />
                <IndexCard
                    work={makeWorkSummary({ id: "posted", title: "Out there", status: "in_progress" })}
                    now={NOW}
                />
            </>,
        );

        // then
        const draft = screen.getByRole("article", { name: "Still tinkering" });
        const posted = screen.getByRole("article", { name: "Out there" });
        expect(within(draft).getByText("draft, only you can see it")).toBeInTheDocument();
        expect(within(posted).queryByText("draft, only you can see it")).not.toBeInTheDocument();
    });

    it("names an anonymous story's writer only to the writer, and tells them readers cannot see it", () => {
        // when
        renderWithProviders(
            <>
                <IndexCard
                    work={makeWorkSummary({ id: "theirs", title: "Unsigned", anonymous: true, author: undefined })}
                    now={NOW}
                />
                <IndexCard work={makeWorkSummary({ id: "mine", title: "Mine, unsigned", anonymous: true })} now={NOW} />
            </>,
        );

        // then
        const theirs = screen.getByRole("article", { name: "Unsigned" });
        const mine = screen.getByRole("article", { name: "Mine, unsigned" });
        expect(theirs).toHaveTextContent("by Anonymous");
        expect(within(theirs).queryByRole("link", { name: "Victorique" })).not.toBeInTheDocument();
        expect(within(mine).getByRole("link", { name: "Victorique" })).toBeInTheDocument();
        expect(mine).toHaveTextContent("(posted anonymously)");
    });

    it("links a story with no fandom to the stories listed under No fandom", () => {
        // when
        renderWithProviders(<IndexCard work={makeWorkSummary({ categories: [] })} now={NOW} />);

        // then
        expect(screen.getByRole("link", { name: "No fandom" })).toHaveAttribute("href", "/browse/no-fandom");
    });

    it("says which language the story is in", () => {
        // when
        renderWithProviders(
            <IndexCard work={makeWorkSummary({ language: "ru", word_count: 611, is_oneshot: true })} now={NOW} />,
        );

        // then
        expect(screen.getByText("611 words, one-shot, in Russian")).toBeInTheDocument();
    });

    it("offers no full summary when the summary fits on the card", () => {
        // when
        renderWithProviders(<IndexCard work={makeWorkSummary({ summary: "A short one." })} now={NOW} />);

        // then
        expect(screen.queryByRole("button", { name: /Full summary/ })).not.toBeInTheDocument();
    });

    it("lifts the card in place to show the whole summary of a story whose summary is cut off", async () => {
        // given
        const user = userEvent.setup();
        overflow.useOverflowing.mockReturnValue([{ current: null }, true]);
        renderWithProviders(
            <IndexCard
                work={makeWorkSummary({ id: "rubicon", title: "Rain over the Wolf", summary: LONG_SUMMARY })}
                now={NOW}
            />,
        );

        // when
        await user.click(screen.getByRole("button", { name: "Full summary of Rain over the Wolf" }));

        // then
        const dialog = screen.getByRole("dialog", { name: "Rain over the Wolf" });
        expect(within(dialog).getByText(/Of course, things couldn't go that simply\./)).toBeInTheDocument();
        expect(within(dialog).getByRole("link", { name: "Open the story" })).toHaveAttribute(
            "href",
            "/stories/rubicon",
        );

        // when
        await user.click(within(dialog).getByRole("button", { name: "Close" }));

        // then
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });

    it("puts the lifted card back on Escape and returns to Full summary", async () => {
        // given
        const user = userEvent.setup();
        overflow.useOverflowing.mockReturnValue([{ current: null }, true]);
        renderWithProviders(
            <IndexCard work={makeWorkSummary({ title: "Rain over the Wolf", summary: LONG_SUMMARY })} now={NOW} />,
        );
        const more = screen.getByRole("button", { name: "Full summary of Rain over the Wolf" });
        await user.click(more);

        // when
        await user.keyboard("{Escape}");

        // then
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
        expect(more).toHaveFocus();
    });

    it("counts the characters and fandoms that do not fit on one row and opens them in place", async () => {
        // given
        const user = userEvent.setup();
        rows.useRowOverflow.mockReturnValue([{ current: null }, { hidden: 1, height: 24 }]);
        renderWithProviders(<IndexCard work={CROSSOVER} now={NOW} />);

        // when
        await user.click(screen.getByRole("button", { name: "+1 more characters and relationships" }));

        // then
        expect(screen.getByRole("button", { name: "Show fewer characters and relationships" })).toHaveAttribute(
            "aria-expanded",
            "true",
        );
        expect(screen.getByRole("link", { name: "Vash the Stampede" }).closest("li")).not.toHaveAttribute("inert");
        expect(screen.getByRole("button", { name: "and 1 more fandom" })).toHaveAttribute("aria-expanded", "false");
    });

    it("keeps what does not fit out of reach until it is opened", () => {
        // given
        rows.useRowOverflow.mockReturnValue([{ current: null }, { hidden: 1, height: 24 }]);

        // when
        renderWithProviders(<IndexCard work={CROSSOVER} now={NOW} />);

        // then
        expect(screen.getByRole("link", { name: "Vash the Stampede" }).closest("li")).toHaveAttribute("inert");
        expect(screen.getByRole("link", { name: "Trigun" }).parentElement).toHaveAttribute("inert");
        expect(screen.getByRole("link", { name: "Naruto Uzumaki" }).closest("li")).not.toHaveAttribute("inert");
        expect(screen.getByRole("link", { name: "Bleach" }).parentElement).not.toHaveAttribute("inert");
    });
});
