import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { formatDate } from "../../domain/works";
import { useCreateInvite, useDeleteInvite } from "../../hooks/mutations/admin";
import { useInvites } from "../../hooks/queries/admin";
import { useCopyText } from "../../hooks/useCopyText";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

export function AdminInvitesPage() {
    usePageTitle("Back office: Invites");
    const { registration_type } = useSiteInfo();
    const { invites, loading, error } = useInvites(0);
    const create = useCreateInvite();
    const remove = useDeleteInvite();
    const copy = useCopyText();

    return (
        <section className={styles.section} aria-labelledby="invites-title">
            <h2 id="invites-title">Invites</h2>
            {registration_type !== "invite" && (
                <Banner tone="info">
                    New accounts do not need an invite right now. Switch New accounts to “Invite code required” in
                    Settings to use these codes.
                </Banner>
            )}
            <div className={styles.actions}>
                <Button variant="primary" disabled={create.isPending} onClick={() => create.mutate()}>
                    Create an invite
                </Button>
            </div>
            {create.error !== null && (
                <Banner tone="danger" takeFocus>
                    {errorMessage(create.error, "The invite could not be created.")}
                </Banner>
            )}
            {create.data !== undefined && (
                <Banner tone="success" title="New invite code">
                    <p className={styles.code}>{create.data.code}</p>
                    <Button size="small" onClick={() => copy.copy(create.data.code)}>
                        {copy.copied ? "Copied" : "Copy code"}
                    </Button>
                </Banner>
            )}
            {remove.error !== null && (
                <Banner tone="danger" takeFocus>
                    {errorMessage(remove.error, "The invite could not be deleted.")}
                </Banner>
            )}
            {error !== null && <Banner tone="danger">{errorMessage(error, "The invites could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading invites…</p>}
            {invites !== null && invites.invites.length === 0 && <p className={styles.muted}>No invites yet.</p>}
            {invites !== null && invites.invites.length > 0 && (
                <ul className={styles.rows}>
                    {invites.invites.map(invite => (
                        <li key={invite.code} className={styles.row}>
                            <span className={styles.code}>{invite.code}</span>
                            <span className={styles.muted}>
                                {invite.used_at === undefined
                                    ? `Created ${formatDate(invite.created_at)}, unused`
                                    : `Used ${formatDate(invite.used_at)}`}
                            </span>
                            {invite.used_at === undefined ? (
                                <div className={styles.actions}>
                                    <Button
                                        size="small"
                                        variant="danger"
                                        disabled={remove.isPending}
                                        onClick={() => remove.mutate(invite.code)}
                                    >
                                        Delete
                                    </Button>
                                </div>
                            ) : (
                                <span />
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}
