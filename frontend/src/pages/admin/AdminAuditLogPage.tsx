import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { SelectField } from "../../components/FormField/controls";
import { Pagination } from "../../components/Pagination/Pagination";
import { AUDIT_ACTION_LABELS, auditActionLabel } from "../../domain/auditLog";
import { formatDate } from "../../domain/works";
import { AUDIT_LOG_PAGE_SIZE, useAuditLog } from "../../hooks/queries/admin";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

const ACTION_OPTIONS = [
    { value: "", label: "Every action" },
    ...Object.entries(AUDIT_ACTION_LABELS).map(([value, label]) => ({ value, label })),
];

function pageFrom(raw: string | null): number {
    const parsed = Number.parseInt(raw ?? "1", 10);

    return Number.isNaN(parsed) || parsed < 1 ? 1 : parsed;
}

export function AdminAuditLogPage() {
    const [params, setParams] = useSearchParams();
    const action = params.get("action") ?? "";
    const page = pageFrom(params.get("page"));
    const { log, loading, error } = useAuditLog(action, (page - 1) * AUDIT_LOG_PAGE_SIZE);

    function hrefFor(target: number): string {
        const next = new URLSearchParams(params);
        next.set("page", String(target));

        return `/admin/audit-log?${next.toString()}`;
    }

    const pageCount = log === null ? 1 : Math.max(1, Math.ceil(log.total / AUDIT_LOG_PAGE_SIZE));

    return (
        <section className={styles.section} aria-labelledby="audit-title">
            <h2 id="audit-title">Audit log</h2>
            <div className={styles.filter}>
                <SelectField
                    label="Show"
                    options={ACTION_OPTIONS}
                    value={action}
                    onChange={event => {
                        const next = new URLSearchParams();
                        if (event.target.value !== "") {
                            next.set("action", event.target.value);
                        }
                        setParams(next);
                    }}
                />
            </div>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The audit log could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading the audit log…</p>}
            {log !== null && log.entries.length === 0 && <p className={styles.muted}>Nothing recorded yet.</p>}
            {log !== null && log.entries.length > 0 && (
                <ul className={styles.rows}>
                    {log.entries.map(entry => (
                        <li key={entry.id} className={styles.entry}>
                            <div className={styles.entryHead}>
                                <strong>{auditActionLabel(entry.action)}</strong>
                                <span className={styles.muted}>{formatDate(entry.created_at)}</span>
                            </div>
                            <span>
                                by {entry.actor_name}
                                {entry.subject_id !== undefined && entry.subject_username !== undefined && (
                                    <>
                                        {", for "}
                                        <Link to={`/admin/users/${entry.subject_id}`}>
                                            {entry.subject_name || entry.subject_username}
                                        </Link>
                                    </>
                                )}
                            </span>
                            {entry.details !== "" && <span className={styles.muted}>{entry.details}</span>}
                        </li>
                    ))}
                </ul>
            )}
            <Pagination label="Audit log pages" page={page} pageCount={pageCount} hrefFor={hrefFor} />
        </section>
    );
}
