import {
    Accessibility,
    defaultPreset,
    type DragEndEvent as DomDragEndEvent,
    type DragOverEvent,
    type DragStartEvent,
    Feedback,
    PointerActivationConstraints,
} from "@dnd-kit/dom";
import { SortableKeyboardPlugin } from "@dnd-kit/dom/sortable";
import { DragDropProvider, type DragEndEvent, type DragMoveEvent, KeyboardSensor, PointerSensor } from "@dnd-kit/react";
import { useSortable } from "@dnd-kit/react/sortable";
import { useRef, useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { ViewList } from "../../components/library/ViewList/ViewList";
import { countFormat, type DropSide, droppedPlace } from "../../domain/works";
import { useMoveWorkOnProfile } from "../../hooks/mutations/works";
import { type MoveAnimation, useMoveAnimation } from "../../hooks/useMoveAnimation";
import type { TableViewMode } from "../../hooks/useTableView";
import type { WorkSummary } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./ProfilePage.module.css";

type DragOperation = DragEndEvent["operation"];

type DropPreview = {
    id: string;
    side: DropSide;
};

export type ArrangedStoriesProps = {
    works: readonly WorkSummary[];
    offset: number;
    total: number;
    view: TableViewMode;
    now: Date;
};

type SortableStoryProps = {
    work: WorkSummary;
    index: number;
    place: number;
    total: number;
    now: Date;
    pending: boolean;
    preview: DropSide | null;
    across: boolean;
    motion: MoveAnimation<HTMLLIElement>;
    onMove: (position: number) => void;
};

type StoryPlaceProps = {
    title: string;
    place: number;
    total: number;
    pending: boolean;
    onMove: (position: number) => void;
};

const POINTER_DISTANCE_PX = 5;

const TOUCH_PRESS_MS = 250;

const TOUCH_TOLERANCE_PX = 5;

const STORY_SENSORS = [
    PointerSensor.configure({
        activationConstraints: event =>
            event.pointerType === "touch"
                ? [new PointerActivationConstraints.Delay({ value: TOUCH_PRESS_MS, tolerance: TOUCH_TOLERANCE_PX })]
                : [new PointerActivationConstraints.Distance({ value: POINTER_DISTANCE_PX })],
    }),
    KeyboardSensor,
];

function titleOf(entity: { data: Record<string, unknown> } | null): string {
    const title = entity?.data.title;

    return typeof title === "string" ? `“${title}”` : "the story";
}

const STORY_PLUGINS = [
    ...defaultPreset.plugins.filter(plugin => plugin !== Feedback && plugin !== Accessibility),
    Feedback.configure({ dropAnimation: null }),
    Accessibility.configure({
        announcements: {
            dragstart: ({ operation: { source } }: DragStartEvent) => `Picked up ${titleOf(source)}.`,
            dragover: ({ operation: { source, target } }: DragOverEvent) =>
                target === null || source?.id === target.id
                    ? undefined
                    : `${titleOf(source)} is over ${titleOf(target)}.`,
            dragend: ({ operation: { source }, canceled }: DomDragEndEvent) =>
                canceled ? `Moving ${titleOf(source)} was cancelled.` : undefined,
        },
    }),
];

function inOrder(works: readonly WorkSummary[], ids: readonly string[]): readonly WorkSummary[] {
    const byId = new Map(works.map(work => [work.id, work]));
    const ordered = ids.flatMap(id => byId.get(id) ?? []);

    return ordered.length === works.length ? ordered : works;
}

function sideOf(operation: DragOperation, across: boolean): DropSide {
    const centre = operation.target?.shape?.center;
    if (centre === undefined) {
        return "before";
    }

    const position = operation.position.current;
    const past = across ? position.x > centre.x : position.y > centre.y;

    return past ? "after" : "before";
}

function columnsOf(operation: DragOperation): number {
    const list = operation.target?.element?.parentElement;
    if (list === null || list === undefined) {
        return 1;
    }

    return getComputedStyle(list)
        .gridTemplateColumns.split(" ")
        .filter(track => track !== "").length;
}

export function ArrangedStories({ works, offset, total, view, now }: ArrangedStoriesProps) {
    const move = useMoveWorkOnProfile();
    const [dropped, setDropped] = useState<readonly string[] | null>(null);
    const shown = dropped === null ? works : inOrder(works, dropped);
    const status = useRef<HTMLParagraphElement>(null);
    const motion = useMoveAnimation<HTMLLIElement>(
        shown.map(work => work.id),
        move.isPending,
        status,
    );
    const [moved, setMoved] = useState("");
    const [preview, setPreview] = useState<DropPreview | null>(null);
    const [across, setAcross] = useState(false);

    const save = (work: WorkSummary, position: number, settled?: () => void) => {
        move.mutate(
            { workId: work.id, position },
            {
                onSuccess: () => {
                    setMoved(
                        `Moved “${work.title}” to position ${countFormat.format(position)} of ${countFormat.format(total)}.`,
                    );
                },
                onError: motion.forget,
                onSettled: settled,
            },
        );
    };

    const dropFor = (operation: DragOperation, sideways: boolean) => {
        const from = shown.findIndex(work => work.id === operation.source?.id);
        const onto = shown.findIndex(work => work.id === operation.target?.id);
        if (from < 0 || onto < 0 || from === onto) {
            return null;
        }

        const travel: DropSide = onto > from ? "after" : "before";
        const side = operation.activatorEvent instanceof KeyboardEvent ? travel : sideOf(operation, sideways);

        return { from, work: shown[from], side, position: droppedPlace(from, onto, side, offset) };
    };

    return (
        <>
            {move.error !== null && (
                <Banner tone="danger">{errorMessage(move.error, "The story could not be moved.")}</Banner>
            )}
            <p ref={status} role="status" tabIndex={-1} className={styles.quiet}>
                {moved === "" ? "Drag a story to move it, or use Earlier, Later and the position box." : moved}
            </p>
            <DragDropProvider
                sensors={STORY_SENSORS}
                plugins={STORY_PLUGINS}
                onDragMove={({ operation }: DragMoveEvent) => {
                    const sideways = view === "cards" && columnsOf(operation) > 1;
                    const drop = dropFor(operation, sideways);
                    const next =
                        drop === null || drop.position === null || operation.target === null
                            ? null
                            : { id: String(operation.target.id), side: drop.side };
                    setAcross(sideways);
                    setPreview(current =>
                        next !== null && current?.id === next.id && current.side === next.side ? current : next,
                    );
                }}
                onDragEnd={({ operation, canceled }: DragEndEvent) => {
                    setPreview(null);
                    if (canceled || move.isPending) {
                        return;
                    }

                    const drop = dropFor(operation, view === "cards" && columnsOf(operation) > 1);
                    if (drop === null || drop.position === null) {
                        return;
                    }

                    const ids = shown.map(work => work.id);
                    const [taken] = ids.splice(drop.from, 1);
                    ids.splice(drop.position - offset - 1, 0, taken);
                    motion.remember(drop.work.id, true);
                    setDropped(ids);
                    save(drop.work, drop.position, () => {
                        setDropped(null);
                    });
                }}
            >
                <ViewList view={view} cardsClassName={styles.arranged}>
                    {shown.map((work, index) => (
                        <SortableStory
                            key={work.id}
                            work={work}
                            index={index}
                            place={offset + index + 1}
                            total={total}
                            now={now}
                            pending={move.isPending}
                            preview={preview?.id === work.id ? preview.side : null}
                            across={across}
                            motion={motion}
                            onMove={position => {
                                motion.remember(work.id);
                                save(work, position);
                            }}
                        />
                    ))}
                </ViewList>
            </DragDropProvider>
        </>
    );
}

function SortableStory({
    work,
    index,
    place,
    total,
    now,
    pending,
    preview,
    across,
    motion,
    onMove,
}: SortableStoryProps) {
    const { ref, isDragSource } = useSortable({
        id: work.id,
        index,
        data: { title: work.title },
        disabled: pending,
        plugins: [SortableKeyboardPlugin],
    });
    const track = motion.track(work.id);
    const classes = [
        styles.arrangedStory,
        isDragSource && styles.dragSource,
        preview !== null && across && styles.across,
        preview === "before" && styles.dropBefore,
        preview === "after" && styles.dropAfter,
    ]
        .filter(Boolean)
        .join(" ");

    return (
        <li
            ref={element => {
                ref(element);
                track(element);
            }}
            role="listitem"
            className={classes}
        >
            <IndexCard work={work} now={now} />
            <StoryPlace title={work.title} place={place} total={total} pending={pending} onMove={onMove} />
        </li>
    );
}

function StoryPlace({ title, place, total, pending, onMove }: StoryPlaceProps) {
    const [seen, setSeen] = useState(place);
    const [wanted, setWanted] = useState(String(place));
    if (seen !== place) {
        setSeen(place);
        setWanted(String(place));
    }
    const target = wanted.trim() === "" ? Number.NaN : Number(wanted);
    const valid = Number.isInteger(target) && target >= 1 && target <= total && target !== place;

    return (
        <form
            className={styles.place}
            aria-label={`Place of ${title}`}
            onSubmit={event => {
                event.preventDefault();
                onMove(target);
            }}
        >
            <div className={styles.placeSteps}>
                <Button
                    size="small"
                    variant="ghost"
                    disabled={place === 1 || pending}
                    aria-label={`Move ${title} earlier`}
                    onClick={() => {
                        onMove(place - 1);
                    }}
                >
                    Earlier
                </Button>
                <Button
                    size="small"
                    variant="ghost"
                    disabled={place === total || pending}
                    aria-label={`Move ${title} later`}
                    onClick={() => {
                        onMove(place + 1);
                    }}
                >
                    Later
                </Button>
            </div>
            <div className={styles.placeJump}>
                <TextField
                    label={`Position of ${title}, out of ${countFormat.format(total)}`}
                    labelHidden
                    type="number"
                    inputMode="numeric"
                    min={1}
                    max={total}
                    value={wanted}
                    className={styles.placeInput}
                    onChange={event => {
                        setWanted(event.target.value);
                    }}
                />
                <Button
                    type="submit"
                    size="small"
                    variant="ghost"
                    disabled={!valid || pending}
                    aria-label={`Move ${title} to that position`}
                >
                    Move
                </Button>
            </div>
        </form>
    );
}
