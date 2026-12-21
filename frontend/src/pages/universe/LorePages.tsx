import { useState } from "react";
import { Link, Navigate, useLocation, useNavigate, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { ChapterBody } from "../../components/ChapterBody/ChapterBody";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { ConfirmDialog } from "../../components/ConfirmDialog/ConfirmDialog";
import { TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { RichTextEditor } from "../../components/RichTextEditor/RichTextEditor";
import { formatDate } from "../../domain/works";
import {
    useCreateLorePage,
    useDeleteLorePage,
    useReorderLore,
    useUpdateLorePage,
} from "../../hooks/mutations/universes";
import { useLore, useLorePage } from "../../hooks/queries/universes";
import type { LorePage } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useUniverse } from "../../hooks/useUniverse";
import styles from "./UniversePage.module.css";

export function UniverseLore() {
    const { universe, isOwner } = useUniverse();
    const { pages, loading, error } = useLore(universe?.id ?? "");
    const reorder = useReorderLore();
    usePageTitle(universe === null ? undefined : `${universe.name}: Lore`);

    if (universe === null) {
        return null;
    }

    const ids = pages.map(page => page.id);
    const move = (from: number, to: number) => {
        const next = [...ids];
        const [moved] = next.splice(from, 1);
        next.splice(to, 0, moved);
        reorder.mutate({ universeId: universe.id, pageIds: next });
    };

    return (
        <div className={styles.lore}>
            {error !== null && <Banner tone="danger">{errorMessage(error, "The lore could not be loaded.")}</Banner>}
            {reorder.error !== null && (
                <Banner tone="danger">{errorMessage(reorder.error, "The lore could not be reordered.")}</Banner>
            )}
            {isOwner && (
                <div className={styles.actions}>
                    <ButtonLink to={`/universes/${universe.id}/lore/new`} variant="primary">
                        Add a lore page
                    </ButtonLink>
                </div>
            )}
            {loading && <p role="status">Loading…</p>}
            {!loading && pages.length === 0 && (
                <p className={styles.empty}>
                    {isOwner
                        ? "No lore yet. Pages you add here (places, history, rules of magic) are listed in your order."
                        : "No lore yet."}
                </p>
            )}
            {pages.length > 0 && (
                <ol className={styles.loreList}>
                    {pages.map((page, index) => (
                        <li key={page.id} className={styles.loreItem}>
                            <span className={styles.loreNumber}>{index + 1}</span>
                            <Link
                                to={`/universes/${universe.id}/lore/${page.id}`}
                                dir="auto"
                                className={styles.loreTitle}
                            >
                                {page.title}
                            </Link>
                            <span className={styles.loreDate}>updated {formatDate(page.updated_at)}</span>
                            {isOwner && (
                                <span className={styles.loreTools}>
                                    <Button
                                        size="small"
                                        variant="ghost"
                                        disabled={index === 0 || reorder.isPending}
                                        aria-label={`Move ${page.title} up`}
                                        onClick={() => {
                                            move(index, index - 1);
                                        }}
                                    >
                                        Up
                                    </Button>
                                    <Button
                                        size="small"
                                        variant="ghost"
                                        disabled={index === pages.length - 1 || reorder.isPending}
                                        aria-label={`Move ${page.title} down`}
                                        onClick={() => {
                                            move(index, index + 1);
                                        }}
                                    >
                                        Down
                                    </Button>
                                </span>
                            )}
                        </li>
                    ))}
                </ol>
            )}
        </div>
    );
}

export function LorePageView() {
    const { pageId = "" } = useParams();
    const { universe, isOwner } = useUniverse();
    const { user } = useAuth();
    const { page, loading, error } = useLorePage(pageId);
    const remove = useDeleteLorePage();
    const navigate = useNavigate();
    const [deleting, setDeleting] = useState(false);
    usePageTitle(page === null || universe === null ? undefined : `${page.title}: ${universe.name}`);

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (page === null || universe === null) {
        return loading ? <p role="status">Loading…</p> : null;
    }

    if (page.universe_id !== universe.id) {
        return <NotFoundPage />;
    }

    const base = `/universes/${universe.id}/lore`;

    return (
        <div className={styles.columns}>
            <PaperSheet labelledBy="lore-title" className={styles.overview}>
                <h2 id="lore-title" className={styles.loreHeading} dir="auto">
                    {page.title}
                </h2>
                <ChapterBody html={page.body} />
                <nav aria-label="Lore pages" className={styles.lorePager}>
                    {page.previous !== undefined ? (
                        <Link to={`${base}/${page.previous.id}`} rel="prev" dir="auto">
                            ← {page.previous.title}
                        </Link>
                    ) : (
                        <span />
                    )}
                    {page.next !== undefined && (
                        <Link to={`${base}/${page.next.id}`} rel="next" dir="auto">
                            {page.next.title} →
                        </Link>
                    )}
                </nav>
                {isOwner && (
                    <div className={styles.actions}>
                        <ButtonLink to={`${base}/${page.id}/edit`} size="small">
                            Edit the page
                        </ButtonLink>
                        <Button
                            size="small"
                            variant="danger"
                            aria-haspopup="dialog"
                            onClick={() => {
                                setDeleting(true);
                            }}
                        >
                            Delete the page
                        </Button>
                        <ConfirmDialog
                            isOpen={deleting}
                            title={`Delete ${page.title}?`}
                            confirm="Delete the page"
                            keep="Keep it"
                            pending={remove.isPending}
                            error={remove.error}
                            fallback="The page could not be deleted."
                            onConfirm={() => {
                                remove.mutate(page.id, {
                                    onSuccess: () => {
                                        navigate(base);
                                    },
                                });
                            }}
                            onClose={() => {
                                setDeleting(false);
                                remove.reset();
                            }}
                        >
                            <p>The page and its comments are removed for good. This cannot be undone.</p>
                        </ConfirmDialog>
                    </div>
                )}
                {!isOwner && user !== null && (
                    <div className={styles.actions}>
                        <ReportButton target={{ type: "lore_page", id: page.id }} what="lore page" />
                    </div>
                )}
            </PaperSheet>
            <div id="comments" className={styles.comments}>
                <CommentsSection target={{ kind: "lore", id: page.id }} blocked={false} />
            </div>
        </div>
    );
}

type LoreFormProps = {
    universeId: string;
    existing: LorePage | null;
};

function LoreForm({ universeId, existing }: LoreFormProps) {
    const navigate = useNavigate();
    const [title, setTitle] = useState(existing?.title ?? "");
    const [body, setBody] = useState(existing?.body ?? "");
    const create = useCreateLorePage();
    const update = useUpdateLorePage();
    const failure = create.error ?? update.error;
    const base = `/universes/${universeId}/lore`;

    return (
        <PaperSheet labelledBy="lore-editor-title">
            <h2 id="lore-editor-title" className={styles.sheetTitle}>
                {existing === null ? "New lore page" : "Edit the lore page"}
            </h2>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    const input = { title, body };
                    if (existing === null) {
                        create.mutate(
                            { universeId, input },
                            {
                                onSuccess: created => {
                                    navigate(`${base}/${created.id}`);
                                },
                            },
                        );
                        return;
                    }

                    update.mutate(
                        { pageId: existing.id, input },
                        {
                            onSuccess: () => {
                                navigate(`${base}/${existing.id}`);
                            },
                        },
                    );
                }}
            >
                <TextField
                    label="Title"
                    maxLength={200}
                    value={title}
                    onChange={event => {
                        setTitle(event.target.value);
                    }}
                />
                <RichTextEditor label="Page" content={body} onChange={setBody} placeholder="Write about your world…" />
                {failure !== null && (
                    <Banner tone="danger">{errorMessage(failure, "The lore page could not be saved.")}</Banner>
                )}
                <div className={styles.actions}>
                    <Button
                        type="submit"
                        variant="primary"
                        disabled={title.trim() === "" || create.isPending || update.isPending}
                    >
                        Save the page
                    </Button>
                    <ButtonLink to={existing === null ? base : `${base}/${existing.id}`} variant="ghost">
                        Cancel
                    </ButtonLink>
                </div>
            </form>
        </PaperSheet>
    );
}

export function LoreEditor() {
    const { pageId = "" } = useParams();
    const { universe } = useUniverse();
    const { page, loading } = useLorePage(pageId);
    const action = page === null ? "New lore page" : `Edit ${page.title}`;
    usePageTitle(universe === null ? undefined : `${action}: ${universe.name}`);

    if (universe === null) {
        return null;
    }

    if (pageId !== "" && page === null) {
        return loading ? <p role="status">Loading…</p> : <NotFoundPage />;
    }

    if (page !== null && page.universe_id !== universe.id) {
        return <NotFoundPage />;
    }

    return <LoreForm key={page?.id ?? "new"} universeId={universe.id} existing={page} />;
}

export function LoreLinkPage() {
    const { pageId = "" } = useParams();
    const { hash } = useLocation();
    const { page, error } = useLorePage(pageId);

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (page !== null) {
        return <Navigate to={`/universes/${page.universe_id}/lore/${page.id}${hash}`} replace />;
    }

    if (error !== null) {
        return <Banner tone="danger">{errorMessage(error, "The lore page could not be found.")}</Banner>;
    }

    return <p role="status">Finding the page…</p>;
}
