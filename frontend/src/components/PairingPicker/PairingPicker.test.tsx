import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import type { PickedCharacter, PickedPairing } from "../../domain/posting";
import { PairingPicker } from "./PairingPicker";

function picked(id: string, name: string): PickedCharacter {
    return { id, name, isOriginal: false, fanMade: false, categoryId: "gosick", isNew: false };
}

const cast = [picked("kazuya", "Kazuya"), picked("victorique", "Victorique"), picked("avril", "Avril")];

function Holder({ initial, onChange }: { initial: PickedPairing[]; onChange: (next: PickedPairing[]) => void }) {
    const [value, setValue] = useState(initial);

    return (
        <PairingPicker
            characters={cast}
            value={value}
            onChange={next => {
                setValue(next);
                onChange(next);
            }}
        />
    );
}

describe("PairingPicker", () => {
    it("shows each pairing as one line until it is opened", () => {
        // when
        render(
            <PairingPicker
                characters={cast}
                value={[
                    { kind: "romantic", side: false, members: ["kazuya", "victorique"], editing: false },
                    { kind: "platonic", side: true, members: ["kazuya", "avril"], editing: false },
                ]}
                onChange={vi.fn()}
            />,
        );

        // then
        expect(screen.getByText("Kazuya × Victorique")).toBeInTheDocument();
        expect(screen.getByText("Kazuya & Avril")).toBeInTheDocument();
        expect(screen.getByText("platonic, side")).toBeInTheDocument();
        expect(screen.queryByRole("group", { name: /Who is in relationship/ })).not.toBeInTheDocument();
    });

    it("opens a new romantic main pairing to pick who is in it", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(<Holder initial={[]} onChange={onChange} />);

        // when
        await user.click(screen.getByRole("button", { name: "Add a relationship" }));
        const members = screen.getByRole("group", { name: "Who is in relationship 1" });
        await user.click(within(members).getByRole("button", { name: "Kazuya" }));
        await user.click(within(members).getByRole("button", { name: "Avril" }));

        // then it stays open, and so not ready to post, until Done
        expect(onChange).toHaveBeenLastCalledWith([
            { kind: "romantic", side: false, members: ["kazuya", "avril"], editing: true },
        ]);
        expect(screen.getByText("Kazuya × Avril")).toBeInTheDocument();
    });

    it("sets a pairing's type and marks it as a side pairing once opened", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(
            <Holder
                initial={[{ kind: "romantic", side: false, members: ["kazuya", "victorique"], editing: false }]}
                onChange={onChange}
            />,
        );

        // when
        await user.click(screen.getByRole("button", { name: "Edit relationship 1" }));
        await user.click(screen.getByRole("button", { name: "Platonic (&)" }));
        await user.click(screen.getByRole("checkbox", { name: "Side relationship, in the background" }));
        await user.click(screen.getByRole("button", { name: "Done with relationship 1" }));

        // then
        expect(onChange).toHaveBeenLastCalledWith([
            { kind: "platonic", side: true, members: ["kazuya", "victorique"], editing: false },
        ]);
        expect(screen.getByText("Kazuya & Victorique")).toBeInTheDocument();
        expect(screen.queryByRole("group", { name: /Who is in relationship/ })).not.toBeInTheDocument();
    });

    it("marks a relationship that is neither romantic nor platonic with a plus", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(
            <Holder
                initial={[{ kind: "romantic", side: false, members: ["kazuya", "victorique"], editing: true }]}
                onChange={onChange}
            />,
        );

        // when
        await user.click(screen.getByRole("button", { name: "Other (+)" }));

        // then
        expect(onChange).toHaveBeenLastCalledWith([
            { kind: "other", side: false, members: ["kazuya", "victorique"], editing: true },
        ]);
        expect(screen.getByText("Kazuya + Victorique")).toBeInTheDocument();
    });

    it("keeps only one pairing open at a time", async () => {
        // given
        const user = userEvent.setup();
        render(
            <Holder
                initial={[
                    { kind: "romantic", side: false, members: ["kazuya", "victorique"], editing: false },
                    { kind: "platonic", side: false, members: ["kazuya", "avril"], editing: false },
                ]}
                onChange={vi.fn()}
            />,
        );

        // when
        await user.click(screen.getByRole("button", { name: "Edit relationship 1" }));
        await user.click(screen.getByRole("button", { name: "Edit relationship 2" }));

        // then
        expect(screen.getAllByRole("group", { name: /Who is in relationship/ })).toHaveLength(1);
        expect(screen.getByRole("group", { name: "Who is in relationship 2" })).toBeInTheDocument();
    });

    it("offers no pairing until the story has two characters", () => {
        // when
        render(<PairingPicker characters={[picked("kazuya", "Kazuya")]} value={[]} onChange={vi.fn()} />);

        // then
        expect(screen.getByRole("button", { name: "Add a relationship" })).toBeDisabled();
    });
});
