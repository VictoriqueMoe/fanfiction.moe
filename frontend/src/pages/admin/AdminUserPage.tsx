import { type SubmitEvent, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { SelectField, TextField } from "../../components/FormField/controls";
import { Modal } from "../../components/Modal/Modal";
import { auditActionLabel } from "../../domain/auditLog";
import { GRANTABLE_ROLES, roleLabel } from "../../domain/roles";
import { formatDate } from "../../domain/works";
import {
    useBanUser,
    useDeleteUser,
    useForceLogout,
    useLockUser,
    useRemoveUserRole,
    useResetUserPassword,
    useSetUserDisplayName,
    useSetUserDisplayNameLock,
    useSetUserEmail,
    useSetUserRole,
    useUnbanUser,
    useUnlockUser,
    useUnverifyUserEmail,
    useVerifyUserEmail,
} from "../../hooks/mutations/admin";
import { useAdminUser, useAdminUserAuditLog } from "../../hooks/queries/admin";
import { useAuth } from "../../hooks/useAuth";
import { useCopyText } from "../../hooks/useCopyText";
import type { AdminUserDetailResponse } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

type PanelProps = {
    user: AdminUserDetailResponse;
};

type FailureProps = {
    error: Error | null;
    fallback: string;
};

function Failure({ error, fallback }: FailureProps) {
    if (error === null) {
        return null;
    }

    return (
        <Banner tone="danger" takeFocus>
            {errorMessage(error, fallback)}
        </Banner>
    );
}

function StandingPanel({ user }: PanelProps) {
    const ban = useBanUser();
    const unban = useUnbanUser();
    const lock = useLockUser();
    const unlock = useUnlockUser();
    const logout = useForceLogout();
    const [banReason, setBanReason] = useState("");
    const [lockReason, setLockReason] = useState("");

    function handleBan(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();
        ban.mutate({ id: user.id, reason: banReason.trim() }, { onSuccess: () => setBanReason("") });
    }

    function handleLock(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();
        lock.mutate({ id: user.id, reason: lockReason.trim() }, { onSuccess: () => setLockReason("") });
    }

    return (
        <section className={styles.panel} aria-labelledby="standing-title">
            <h3 id="standing-title">Standing</h3>
            <Failure error={ban.error ?? unban.error} fallback="The ban could not be changed." />
            <Failure error={lock.error ?? unlock.error} fallback="The lock could not be changed." />
            <Failure error={logout.error} fallback="The member could not be logged out." />
            {user.banned ? (
                <div className={styles.form}>
                    <p>
                        Banned{user.banned_at !== undefined && ` on ${formatDate(user.banned_at)}`}
                        {user.banned_by !== undefined &&
                            ` by ${user.banned_by.display_name || user.banned_by.username}`}
                        .{user.ban_reason !== undefined && user.ban_reason !== "" && ` Reason: ${user.ban_reason}`}
                    </p>
                    <div className={styles.actions}>
                        <Button disabled={unban.isPending} onClick={() => unban.mutate(user.id)}>
                            Lift the ban
                        </Button>
                    </div>
                </div>
            ) : (
                <form className={styles.form} onSubmit={handleBan}>
                    <TextField
                        label="Reason for a ban"
                        hint="Banning logs them out everywhere and refuses every request."
                        value={banReason}
                        onChange={event => setBanReason(event.target.value)}
                    />
                    <div className={styles.actions}>
                        <Button type="submit" variant="danger" disabled={ban.isPending}>
                            Ban
                        </Button>
                    </div>
                </form>
            )}
            {user.locked ? (
                <div className={styles.form}>
                    <p>
                        Locked{user.locked_at !== undefined && ` on ${formatDate(user.locked_at)}`}.
                        {user.lock_reason !== undefined && user.lock_reason !== "" && ` Reason: ${user.lock_reason}`}
                    </p>
                    <div className={styles.actions}>
                        <Button disabled={unlock.isPending} onClick={() => unlock.mutate(user.id)}>
                            Unlock
                        </Button>
                    </div>
                </div>
            ) : (
                <form className={styles.form} onSubmit={handleLock}>
                    <TextField
                        label="Reason for a lock"
                        hint="A locked member can still read, but cannot post, comment or change their account."
                        value={lockReason}
                        onChange={event => setLockReason(event.target.value)}
                    />
                    <div className={styles.actions}>
                        <Button type="submit" disabled={lock.isPending}>
                            Lock
                        </Button>
                    </div>
                </form>
            )}
            <div className={styles.actions}>
                <Button disabled={logout.isPending} onClick={() => logout.mutate(user.id)}>
                    Log out everywhere
                </Button>
                {logout.isSuccess && <p role="status">Every session of theirs has ended.</p>}
            </div>
        </section>
    );
}

function RolePanel({ user }: PanelProps) {
    const setRole = useSetUserRole();
    const removeRole = useRemoveUserRole();
    const current = user.role ?? "";
    const [chosen, setChosen] = useState(current);

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        if (chosen === current) {
            return;
        }

        if (chosen === "") {
            removeRole.mutate({ id: user.id, role: current });
            return;
        }

        setRole.mutate({ id: user.id, role: chosen });
    }

    const options = [
        { value: "", label: "Member" },
        ...GRANTABLE_ROLES.map(role => ({ value: role, label: roleLabel(role) })),
    ];

    return (
        <section className={styles.panel} aria-labelledby="role-title">
            <h3 id="role-title">Role</h3>
            <Failure error={setRole.error ?? removeRole.error} fallback="The role could not be changed." />
            {current === "super_admin" ? (
                <p>Super admin. This role cannot be changed here.</p>
            ) : (
                <form className={styles.form} onSubmit={handleSubmit}>
                    <SelectField
                        label="Role"
                        labelHidden
                        hint="You can only give roles below your own."
                        options={options}
                        value={chosen}
                        onChange={event => setChosen(event.target.value)}
                    />
                    <div className={styles.actions}>
                        <Button
                            type="submit"
                            disabled={setRole.isPending || removeRole.isPending || chosen === current}
                        >
                            Save role
                        </Button>
                    </div>
                </form>
            )}
        </section>
    );
}

function EmailPanel({ user }: PanelProps) {
    const { permissions } = useAuth();
    const setEmail = useSetUserEmail();
    const verify = useVerifyUserEmail();
    const unverify = useUnverifyUserEmail();
    const [email, setEmailDraft] = useState("");

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();
        setEmail.mutate({ id: user.id, email: email.trim() }, { onSuccess: () => setEmailDraft("") });
    }

    return (
        <section className={styles.panel} aria-labelledby="email-title">
            <h3 id="email-title">Email</h3>
            <Failure error={setEmail.error} fallback="The email address could not be changed." />
            <Failure error={verify.error ?? unverify.error} fallback="The verification could not be changed." />
            <p>
                {user.email === undefined || user.email === "" ? "No email address." : user.email}{" "}
                <span className={styles.muted}>{user.email_verified ? "(verified)" : "(not verified)"}</span>
            </p>
            {permissions.includes("set_email_verified") && (
                <div className={styles.actions}>
                    {user.email_verified ? (
                        <Button disabled={unverify.isPending} onClick={() => unverify.mutate(user.id)}>
                            Mark as not verified
                        </Button>
                    ) : (
                        <Button disabled={verify.isPending} onClick={() => verify.mutate(user.id)}>
                            Mark as verified
                        </Button>
                    )}
                </div>
            )}
            {permissions.includes("manage_user_email") && (
                <form className={styles.form} onSubmit={handleSubmit}>
                    <TextField
                        label="New email address"
                        type="email"
                        value={email}
                        onChange={event => setEmailDraft(event.target.value)}
                    />
                    <div className={styles.actions}>
                        <Button type="submit" disabled={setEmail.isPending || email.trim() === ""}>
                            Change email
                        </Button>
                    </div>
                </form>
            )}
        </section>
    );
}

function DisplayNamePanel({ user }: PanelProps) {
    const setName = useSetUserDisplayName();
    const setLock = useSetUserDisplayNameLock();
    const [name, setNameDraft] = useState(user.display_name);

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();
        setName.mutate({ id: user.id, displayName: name });
    }

    return (
        <section className={styles.panel} aria-labelledby="name-title">
            <h3 id="name-title">Display name</h3>
            <Failure error={setName.error} fallback="The display name could not be changed." />
            <Failure error={setLock.error} fallback="The display name lock could not be changed." />
            <form className={styles.form} onSubmit={handleSubmit}>
                <TextField
                    label="Display name"
                    labelHidden
                    value={name}
                    onChange={event => setNameDraft(event.target.value)}
                />
                <div className={styles.actions}>
                    <Button type="submit" disabled={setName.isPending || name === user.display_name}>
                        Save display name
                    </Button>
                </div>
            </form>
            <Choice
                type="checkbox"
                label="Stop them changing it"
                hint="Use this after replacing an offensive name."
                checked={user.display_name_locked}
                disabled={setLock.isPending}
                onChange={event => setLock.mutate({ id: user.id, locked: event.target.checked })}
            />
        </section>
    );
}

function PasswordPanel({ user }: PanelProps) {
    const reset = useResetUserPassword();
    const copy = useCopyText();

    return (
        <section className={styles.panel} aria-labelledby="password-title">
            <h3 id="password-title">Password</h3>
            <p className={styles.muted}>
                Sets a new random password and logs them out everywhere. Pass it to them privately; they can change it
                after logging in.
            </p>
            <Failure error={reset.error} fallback="The password could not be reset." />
            {reset.data !== undefined && (
                <Banner tone="warning" title="New password, shown once">
                    <p className={styles.code}>{reset.data.password}</p>
                    <Button size="small" onClick={() => copy.copy(reset.data.password)}>
                        {copy.copied ? "Copied" : "Copy password"}
                    </Button>
                </Banner>
            )}
            <div className={styles.actions}>
                <Button disabled={reset.isPending} onClick={() => reset.mutate(user.id)}>
                    Reset password
                </Button>
            </div>
        </section>
    );
}

function DeletePanel({ user }: PanelProps) {
    const remove = useDeleteUser();
    const navigate = useNavigate();
    const [open, setOpen] = useState(false);
    const [typed, setTyped] = useState("");

    function close() {
        setOpen(false);
        setTyped("");
        remove.reset();
    }

    return (
        <section className={styles.panel} aria-labelledby="delete-title">
            <h3 id="delete-title">Delete account</h3>
            <p className={styles.muted}>Removes the account and everything it owns. This cannot be undone.</p>
            <div className={styles.actions}>
                <Button variant="danger" onClick={() => setOpen(true)}>
                    Delete account
                </Button>
            </div>
            <Modal
                isOpen={open}
                onClose={close}
                title={`Delete ${user.username}?`}
                footer={
                    <>
                        <Button onClick={close}>Cancel</Button>
                        <Button
                            variant="danger"
                            disabled={typed !== user.username || remove.isPending}
                            onClick={() => remove.mutate(user.id, { onSuccess: () => navigate("/admin/users") })}
                        >
                            Delete for good
                        </Button>
                    </>
                }
            >
                <div className={styles.form}>
                    <Failure error={remove.error} fallback="The account could not be deleted." />
                    <TextField
                        label={`Type ${user.username} to confirm`}
                        autoComplete="off"
                        value={typed}
                        onChange={event => setTyped(event.target.value)}
                    />
                </div>
            </Modal>
        </section>
    );
}

function UserAuditLog({ user }: PanelProps) {
    const { log, loading, error } = useAdminUserAuditLog(user.id, 0);

    return (
        <section className={styles.panel} aria-labelledby="history-title">
            <h3 id="history-title">History</h3>
            {error !== null && <Banner tone="danger">{errorMessage(error, "The history could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading history…</p>}
            {log !== null && log.entries.length === 0 && <p className={styles.muted}>Nothing recorded yet.</p>}
            {log !== null && log.entries.length > 0 && (
                <ul className={styles.rows}>
                    {log.entries.map(entry => (
                        <li key={entry.id} className={styles.entry}>
                            <div className={styles.entryHead}>
                                <strong>{auditActionLabel(entry.action)}</strong>
                                <span className={styles.muted}>{formatDate(entry.created_at)}</span>
                            </div>
                            <span className={styles.muted}>
                                by {entry.actor_name}
                                {entry.details !== "" && `: ${entry.details}`}
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}

export function AdminUserPage() {
    const { userId = "" } = useParams();
    const { permissions } = useAuth();
    const { user, loading, error } = useAdminUser(userId);

    if (loading) {
        return <p role="status">Loading the member…</p>;
    }

    if (error !== null || user === null) {
        return (
            <section className={styles.section}>
                <Banner tone="danger">{errorMessage(error, "This member could not be loaded.")}</Banner>
                <Link to="/admin/users">Back to members</Link>
            </section>
        );
    }

    return (
        <section className={styles.section} aria-labelledby="member-title">
            <Link to="/admin/users">Back to members</Link>
            <h2 id="member-title">{user.display_name || user.username}</h2>
            <dl className={styles.facts}>
                <dt>Username</dt>
                <dd>@{user.username}</dd>
                <dt>Role</dt>
                <dd>{roleLabel(user.role)}</dd>
                <dt>Joined</dt>
                <dd>{formatDate(user.created_at)}</dd>
            </dl>
            <div className={styles.grid}>
                {permissions.includes("ban_user") && <StandingPanel user={user} />}
                {permissions.includes("manage_roles") && <RolePanel key={user.role ?? ""} user={user} />}
                {(permissions.includes("manage_user_email") || permissions.includes("set_email_verified")) && (
                    <EmailPanel user={user} />
                )}
                {permissions.includes("manage_user_account") && (
                    <DisplayNamePanel key={user.display_name} user={user} />
                )}
                {permissions.includes("reset_password") && <PasswordPanel user={user} />}
                {permissions.includes("delete_any_user") && <DeletePanel user={user} />}
                {permissions.includes("view_audit_log") && <UserAuditLog user={user} />}
            </div>
        </section>
    );
}
