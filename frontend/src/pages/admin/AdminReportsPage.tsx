import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { RequestSlip, RequestSlipList } from "../../components/library/RequestSlip/RequestSlip";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { TextLink } from "../../components/TextLink/TextLink";
import { ToggleGroup } from "../../components/ToggleGroup/ToggleGroup";
import { REPORT_TARGET_LABELS, reportHref } from "../../domain/reports";
import { formatDate } from "../../domain/works";
import { useResolveReport } from "../../hooks/mutations/reports";
import { useReports } from "../../hooks/queries/reports";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useTableView } from "../../hooks/useTableView";
import type { Report, ReportStatus } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminReportsPage.module.css";

const STATUS_OPTIONS: readonly { value: ReportStatus; label: string }[] = [
    { value: "open", label: "Waiting" },
    { value: "resolved", label: "Dealt with" },
    { value: "all", label: "All" },
];

function statusFrom(raw: string | null): ReportStatus {
    return raw === "resolved" || raw === "all" ? raw : "open";
}

function ReportSlip({ report }: { report: Report }) {
    const resolve = useResolveReport();
    const [note, setNote] = useState("");
    const href = reportHref(report);
    const label = REPORT_TARGET_LABELS[report.target_type];

    return (
        <RequestSlip stamp={report.status === "open" ? "waiting" : "dealt with"}>
            <h3 className={styles.what}>
                A {label}
                {href !== null && (
                    <>
                        {" · "}
                        <Link to={href}>open it</Link>
                    </>
                )}
            </h3>
            {report.excerpt !== "" && (
                <blockquote className={styles.excerpt} dir="auto">
                    {report.excerpt}
                </blockquote>
            )}
            <dl className={styles.facts}>
                <div>
                    <dt>Why</dt>
                    <dd>
                        <SimpleText html={report.reason} />
                    </dd>
                </div>
                {report.subject !== undefined && (
                    <div>
                        <dt>Whose</dt>
                        <dd>
                            <AuthorLink author={report.subject} />{" "}
                            <span className={styles.muted}>@{report.subject.username}</span> ·{" "}
                            <TextLink to={`/admin/users/${report.subject.id}`} tone="muted">
                                Manage
                            </TextLink>
                        </dd>
                    </div>
                )}
                <div>
                    <dt>Sent by</dt>
                    <dd>
                        <AuthorLink author={report.reporter} /> on {formatDate(report.created_at)} ·{" "}
                        <TextLink to={`/admin/users/${report.reporter.id}`} tone="muted">
                            Manage
                        </TextLink>
                    </dd>
                </div>
                {report.status === "resolved" && (
                    <div>
                        <dt>Dealt with</dt>
                        <dd dir="auto">
                            {report.resolved_by_username !== undefined && report.resolved_by_username !== "" ? (
                                <>
                                    by{" "}
                                    <AuthorLink
                                        author={{
                                            username: report.resolved_by_username,
                                            display_name: report.resolved_by ?? "",
                                        }}
                                    />
                                </>
                            ) : (
                                "by a moderator who has since left"
                            )}
                            {report.resolved_at !== undefined && ` on ${formatDate(report.resolved_at)}`}
                            {report.resolution_comment !== undefined && report.resolution_comment !== "" && (
                                <SimpleText html={report.resolution_comment} />
                            )}
                        </dd>
                    </div>
                )}
            </dl>
            {report.status === "open" && (
                <form
                    className={styles.resolve}
                    onSubmit={event => {
                        event.preventDefault();
                        resolve.mutate({ id: report.id, comment: note });
                    }}
                >
                    <SimpleTextEditor
                        label="Note to the person who reported it (optional)"
                        rows={2}
                        maxLength={2000}
                        value={note}
                        onChange={setNote}
                    />
                    {resolve.error !== null && (
                        <Banner tone="danger">{errorMessage(resolve.error, "The report could not be closed.")}</Banner>
                    )}
                    <div className={styles.actions}>
                        <Button type="submit" variant="primary" disabled={resolve.isPending}>
                            Mark as dealt with
                        </Button>
                    </div>
                </form>
            )}
        </RequestSlip>
    );
}

export function AdminReportsPage() {
    usePageTitle("Back office: Reports");
    const [params] = useSearchParams();
    const table = usePagedList();
    const view = useTableView();
    const status = statusFrom(params.get("status"));
    const { reports, loading, error } = useReports(status, table.query);
    const list = reports?.reports ?? [];

    return (
        <section className={styles.section} aria-labelledby="reports-title">
            <h2 id="reports-title">Reports</h2>
            <p className={styles.muted}>
                What members reported, newest first. Open the reported piece to remove it or act on the member from
                their admin page, then mark the report as dealt with. The person who reported it gets a note, with yours
                if you write one.
            </p>
            <ToggleGroup
                label="Which reports"
                value={status}
                options={STATUS_OPTIONS}
                onChange={next => {
                    table.setFilter("status", next === "open" ? null : next);
                }}
            />
            {error !== null && <Banner tone="danger">{errorMessage(error, "The reports could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading…</p>}
            <PaginatedTable
                label="Reports"
                table={table}
                total={reports?.total ?? null}
                view={view}
                empty={status === "open" ? "Nothing waiting. All quiet." : "No reports here."}
            >
                {list.length > 0 && (
                    <RequestSlipList view={view.mode}>
                        {list.map(report => (
                            <ReportSlip key={report.id} report={report} />
                        ))}
                    </RequestSlipList>
                )}
            </PaginatedTable>
        </section>
    );
}
