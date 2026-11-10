import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { SelectField } from "../../components/FormField/controls";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { AUDIT_ACTION_LABELS, auditActionLabel } from "../../domain/auditLog";
import { formatDate } from "../../domain/works";
import { useAuditLog } from "../../hooks/queries/admin";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

const ACTION_OPTIONS = [
    { value: "", label: "Every action" },
    ...Object.entries(AUDIT_ACTION_LABELS).map(([value, label]) => ({ value, label })),
];

export function AdminAuditLogPage() {
    usePageTitle("Back office: Audit log");
    const [params] = useSearchParams();
    const table = usePagedList();
    const action = params.get("action") ?? "";
    const { log, loading, error } = useAuditLog(action, table.query);

    return (
        <section className={styles.section} aria-labelledby="audit-title">
            <h2 id="audit-title">Audit log</h2>
            <div className={styles.filter}>
                <SelectField
                    label="Show"
                    options={ACTION_OPTIONS}
                    value={action}
                    onChange={event => {
                        table.setFilter("action", event.target.value);
                    }}
                />
            </div>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The audit log could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading the audit log…</p>}
            <PaginatedTable label="Audit log" table={table} total={log?.total ?? null} empty="Nothing recorded yet.">
                <ul className={styles.rows}>
                    {(log?.entries ?? []).map(entry => (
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
            </PaginatedTable>
        </section>
    );
}
