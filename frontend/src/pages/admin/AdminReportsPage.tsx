import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextAreaField } from "../../components/FormField/controls";
import { RequestSlip, RequestSlipList } from "../../components/library/RequestSlip/RequestSlip";
import { Pagination } from "../../components/Pagination/Pagination";
import { ToggleGroup } from "../../components/ToggleGroup/ToggleGroup";
import { pageFrom } from "../../domain/filters";
import { REPORT_TARGET_LABELS, reportHref } from "../../domain/reports";
import { authorName, formatDate } from "../../domain/works";
import { useResolveReport } from "../../hooks/mutations/reports";
import { REPORTS_PAGE_SIZE, useReports } from "../../hooks/queries/reports";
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
                    <dd dir="auto">{report.reason}</dd>
                </div>
                {report.subject !== undefined && (
                    <div>
                        <dt>Whose</dt>
                        <dd>
                            <Link to={`/admin/users/${report.subject.id}`} dir="auto">
                                {authorName(report.subject)}
                            </Link>{" "}
                            <span className={styles.muted}>@{report.subject.username}</span>
                        </dd>
                    </div>
                )}
                <div>
                    <dt>Sent by</dt>
                    <dd>
                        <Link to={`/admin/users/${report.reporter.id}`} dir="auto">
                            {authorName(report.reporter)}
                        </Link>{" "}
                        on {formatDate(report.created_at)}
                    </dd>
                </div>
                {report.status === "resolved" && (
                    <div>
                        <dt>Dealt with</dt>
                        <dd dir="auto">
                            {report.resolved_by !== undefined && report.resolved_by !== ""
                                ? `by ${report.resolved_by}`
                                : "by a moderator who has since left"}
                            {report.resolved_at !== undefined && ` on ${formatDate(report.resolved_at)}`}
                            {report.resolution_comment !== undefined &&
                                report.resolution_comment !== "" &&
                                `: ${report.resolution_comment}`}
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
                    <TextAreaField
                        label="Note to the person who reported it (optional)"
                        rows={2}
                        maxLength={2000}
                        value={note}
                        onChange={event => {
                            setNote(event.target.value);
                        }}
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
    const [params, setParams] = useSearchParams();
    const status = statusFrom(params.get("status"));
    const page = pageFrom(params);
    const { reports, loading, error } = useReports(status, (page - 1) * REPORTS_PAGE_SIZE);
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
                    setParams(next === "open" ? {} : { status: next });
                }}
            />
            {error !== null && <Banner tone="danger">{errorMessage(error, "The reports could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading…</p>}
            {reports !== null && list.length === 0 && (
                <p className={styles.empty}>{status === "open" ? "Nothing waiting. All quiet." : "No reports here."}</p>
            )}
            {list.length > 0 && (
                <RequestSlipList>
                    {list.map(report => (
                        <ReportSlip key={report.id} report={report} />
                    ))}
                </RequestSlipList>
            )}
            <Pagination
                label="Pages of reports"
                page={page}
                pageCount={Math.max(1, Math.ceil((reports?.total ?? 0) / REPORTS_PAGE_SIZE))}
                hrefFor={target => {
                    const next = new URLSearchParams(params);
                    next.set("page", String(target));
                    return `/admin/reports?${next.toString()}`;
                }}
            />
        </section>
    );
}
