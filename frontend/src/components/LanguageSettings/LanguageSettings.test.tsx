import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { LanguageSettings } from "./LanguageSettings";

vi.mock("../../hooks/queries/works", () => ({
    useLanguages: () => ({
        languages: [
            { code: "en", name: "English" },
            { code: "de", name: "German" },
            { code: "ja", name: "Japanese" },
        ],
    }),
}));

describe("LanguageSettings", () => {
    it("adds a language picked from the list", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(
            <LanguageSettings value={{ defaultLanguage: "en", storyLanguages: ["en"] }} onChange={onChange} />,
        );

        // when
        await user.type(screen.getByRole("combobox", { name: /Only show stories in/ }), "Ger");
        await user.click(within(screen.getByRole("listbox")).getByRole("option", { name: "German" }));

        // then
        expect(onChange).toHaveBeenCalledWith({ defaultLanguage: "en", storyLanguages: ["en", "de"] });
    });

    it("offers the languages whose name starts with what was typed first", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(
            <LanguageSettings value={{ defaultLanguage: "en", storyLanguages: [] }} onChange={vi.fn()} />,
        );

        // when
        await user.type(screen.getByRole("combobox", { name: /Only show stories in/ }), "e");

        // then
        const offered = within(screen.getByRole("listbox")).getAllByRole("option");
        expect(offered.map(option => option.textContent)).toEqual(["English", "German", "Japanese"]);
    });

    it("offers only the languages not picked yet", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(
            <LanguageSettings value={{ defaultLanguage: "en", storyLanguages: ["en"] }} onChange={vi.fn()} />,
        );

        // when
        await user.click(screen.getByRole("combobox", { name: /Only show stories in/ }));

        // then
        const offered = within(screen.getByRole("listbox"));
        expect(offered.queryByRole("option", { name: "English" })).not.toBeInTheDocument();
        expect(offered.getByRole("option", { name: "Japanese" })).toBeInTheDocument();
    });

    it("takes a language out when its pill is pressed", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(
            <LanguageSettings value={{ defaultLanguage: "de", storyLanguages: ["en", "de"] }} onChange={onChange} />,
        );

        // when
        await user.click(screen.getByRole("button", { name: "Stop showing stories in English" }));

        // then
        expect(onChange).toHaveBeenCalledWith({ defaultLanguage: "de", storyLanguages: ["de"] });
    });

    it("changes the default language", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(
            <LanguageSettings value={{ defaultLanguage: "en", storyLanguages: [] }} onChange={onChange} />,
        );

        // when
        await user.selectOptions(screen.getByRole("combobox", { name: /Default language/ }), "ja");

        // then
        expect(onChange).toHaveBeenCalledWith({ defaultLanguage: "ja", storyLanguages: [] });
    });
});
