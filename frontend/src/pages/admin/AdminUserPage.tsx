import { type ReactNode, type SubmitEvent, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { ConfirmDialog } from "../../components/ConfirmDialog/ConfirmDialog";
import { SelectField, TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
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
import { usePageTitle } from "../../hooks/usePageTitle";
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

type StandingAction = "ban" | "lock" | "logout";

type StandingQuestion = {
    title: string;
    confirm: string;
    body: string;
    fallback: string;
    pending: boolean;
    error: Error | null;
    act: () => void;
};

type MemberSection = {
    id: string;
    title: string;
    description: string;
    shown: boolean;
    panel: ReactNode;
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
    const [asking, setAsking] = useState<StandingAction | null>(null);

    const questions: Record<StandingAction, StandingQuestion> = {
        ban: {
            title: `Ban ${user.username}?`,
            confirm: "Ban",
            body: "Banning logs them out everywhere and refuses every request until the ban is lifted.",
            fallback: "The ban could not be changed.",
            pending: ban.isPending,
            error: ban.error,
            act: () => {
                ban.mutate(
                    { id: user.id, reason: banReason.trim() },
                    {
                        onSuccess: () => {
                            setBanReason("");
                            setAsking(null);
                        },
                    },
                );
            },
        },
        lock: {
            title: `Lock ${user.username}?`,
            confirm: "Lock",
            body: "A locked member can still read, but cannot post, comment or change their account until unlocked.",
            fallback: "The lock could not be changed.",
            pending: lock.isPending,
            error: lock.error,
            act: () => {
                lock.mutate(
                    { id: user.id, reason: lockReason.trim() },
                    {
                        onSuccess: () => {
                            setLockReason("");
                            setAsking(null);
                        },
                    },
                );
            },
        },
        logout: {
            title: `Log ${user.username} out everywhere?`,
            confirm: "Log out everywhere",
            body: "Ends every session they have, on every device. They can log in again straight away.",
            fallback: "The member could not be logged out.",
            pending: logout.isPending,
            error: logout.error,
            act: () => {
                logout.mutate(user.id, {
                    onSuccess: () => {
                        setAsking(null);
                    },
                });
            },
        },
    };
    const question = asking === null ? null : questions[asking];

    function handleBan(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();
        setAsking("ban");
    }

    function handleLock(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();
        setAsking("lock");
    }

    function closeQuestion() {
        setAsking(null);

        if (asking === "ban") {
            ban.reset();
        }

        if (asking === "lock") {
            lock.reset();
        }

        if (asking === "logout" && logout.isError) {
            logout.reset();
        }
    }

    return (
        <div className={styles.form}>
            <Failure error={unban.error} fallback="The ban could not be changed." />
            <Failure error={unlock.error} fallback="The lock could not be changed." />
            {user.banned ? (
                <div className={styles.textRow}>
                    <p>
                        Banned{user.banned_at !== undefined && ` on ${formatDate(user.banned_at)}`}
                        {user.banned_by !== undefined && (
                            <>
                                {" by "}
                                <AuthorLink author={user.banned_by} />
                            </>
                        )}
                        .{user.ban_reason !== undefined && user.ban_reason !== "" && ` Reason: ${user.ban_reason}`}
                    </p>
                    <Button disabled={unban.isPending} onClick={() => unban.mutate(user.id)}>
                        Lift the ban
                    </Button>
                </div>
            ) : (
                <form className={styles.addRow} onSubmit={handleBan}>
                    <TextField
                        label="Reason for a ban"
                        hint="Banning logs them out everywhere and refuses every request."
                        value={banReason}
                        onChange={event => setBanReason(event.target.value)}
                    />
                    <Button type="submit" variant="danger" aria-haspopup="dialog">
                        Ban
                    </Button>
                </form>
            )}
            {user.locked ? (
                <div className={styles.textRow}>
                    <p>
                        Locked{user.locked_at !== undefined && ` on ${formatDate(user.locked_at)}`}.
                        {user.lock_reason !== undefined && user.lock_reason !== "" && ` Reason: ${user.lock_reason}`}
                    </p>
                    <Button disabled={unlock.isPending} onClick={() => unlock.mutate(user.id)}>
                        Unlock
                    </Button>
                </div>
            ) : (
                <form className={styles.addRow} onSubmit={handleLock}>
                    <TextField
                        label="Reason for a lock"
                        hint="A locked member can still read, but cannot post, comment or change their account."
                        value={lockReason}
                        onChange={event => setLockReason(event.target.value)}
                    />
                    <Button type="submit" aria-haspopup="dialog">
                        Lock
                    </Button>
                </form>
            )}
            <div className={styles.textRow}>
                <p className={styles.muted}>Ends every session they have, on every device.</p>
                <Button aria-haspopup="dialog" onClick={() => setAsking("logout")}>
                    Log out everywhere
                </Button>
            </div>
            {logout.isSuccess && <p role="status">Every session of theirs has ended.</p>}
            {question !== null && (
                <ConfirmDialog
                    isOpen
                    title={question.title}
                    confirm={question.confirm}
                    keep="Cancel"
                    pending={question.pending}
                    error={question.error}
                    fallback={question.fallback}
                    onConfirm={question.act}
                    onClose={closeQuestion}
                >
                    <p>{question.body}</p>
                </ConfirmDialog>
            )}
        </div>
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

    if (current === "super_admin") {
        return <p>Super admin. This role cannot be changed here.</p>;
    }

    return (
        <div className={styles.form}>
            <Failure error={setRole.error ?? removeRole.error} fallback="The role could not be changed." />
            <form className={styles.addRow} onSubmit={handleSubmit}>
                <SelectField
                    label="Role"
                    labelHidden
                    options={options}
                    value={chosen}
                    onChange={event => setChosen(event.target.value)}
                />
                <Button type="submit" disabled={setRole.isPending || removeRole.isPending || chosen === current}>
                    Save role
                </Button>
            </form>
        </div>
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
        <div className={styles.form}>
            <Failure error={setEmail.error} fallback="The email address could not be changed." />
            <Failure error={verify.error ?? unverify.error} fallback="The verification could not be changed." />
            <div className={styles.textRow}>
                <p>
                    {user.email === undefined || user.email === "" ? "No email address." : user.email}{" "}
                    <span className={styles.muted}>{user.email_verified ? "(verified)" : "(not verified)"}</span>
                </p>
                {permissions.includes("set_email_verified") &&
                    (user.email_verified ? (
                        <Button disabled={unverify.isPending} onClick={() => unverify.mutate(user.id)}>
                            Mark as not verified
                        </Button>
                    ) : (
                        <Button variant="primary" disabled={verify.isPending} onClick={() => verify.mutate(user.id)}>
                            Mark as verified
                        </Button>
                    ))}
            </div>
            {permissions.includes("manage_user_email") && (
                <form className={styles.addRow} onSubmit={handleSubmit}>
                    <TextField
                        label="New email address"
                        type="email"
                        value={email}
                        onChange={event => setEmailDraft(event.target.value)}
                    />
                    <Button type="submit" disabled={setEmail.isPending || email.trim() === ""}>
                        Change email
                    </Button>
                </form>
            )}
        </div>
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
        <div className={styles.form}>
            <Failure error={setName.error} fallback="The display name could not be changed." />
            <Failure error={setLock.error} fallback="The display name lock could not be changed." />
            <form className={styles.addRow} onSubmit={handleSubmit}>
                <TextField
                    label="Display name"
                    labelHidden
                    value={name}
                    onChange={event => setNameDraft(event.target.value)}
                />
                <Button type="submit" disabled={setName.isPending || name === user.display_name}>
                    Save display name
                </Button>
            </form>
            <Choice
                type="checkbox"
                label="Stop them changing it"
                hint="Use this after replacing an offensive name."
                checked={user.display_name_locked}
                disabled={setLock.isPending}
                onChange={event => setLock.mutate({ id: user.id, locked: event.target.checked })}
            />
        </div>
    );
}

function PasswordPanel({ user }: PanelProps) {
    const reset = useResetUserPassword();
    const copy = useCopyText();
    const [asking, setAsking] = useState(false);

    return (
        <>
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
                <Button aria-haspopup="dialog" onClick={() => setAsking(true)}>
                    Reset password
                </Button>
            </div>
            <ConfirmDialog
                isOpen={asking}
                title={`Reset ${user.username}'s password?`}
                confirm="Reset password"
                keep="Cancel"
                pending={reset.isPending}
                error={null}
                fallback="The password could not be reset."
                onConfirm={() => {
                    reset.mutate(user.id, {
                        onSettled: () => {
                            setAsking(false);
                        },
                    });
                }}
                onClose={() => setAsking(false)}
            >
                <p>
                    Their current password stops working and they are logged out everywhere. You are shown the new
                    password once, to pass on to them.
                </p>
            </ConfirmDialog>
        </>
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
        <>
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
                            onClick={() =>
                                remove.mutate(user.id, {
                                    onSuccess: () => navigate("/admin/users", { state: { deleted: user.username } }),
                                })
                            }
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
        </>
    );
}

function UserAuditLog({ user }: PanelProps) {
    const { log, loading, error } = useAdminUserAuditLog(user.id, 0);

    return (
        <>
            {error !== null && <Banner tone="danger">{errorMessage(error, "The history could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading history…</p>}
            {log !== null && log.entries.length === 0 && <p className={styles.muted}>Nothing recorded yet.</p>}
            {log !== null && log.entries.length > 0 && (
                <ul className={styles.history}>
                    {log.entries.map(entry => (
                        <li key={entry.id} className={styles.entry}>
                            <div className={styles.entryHead}>
                                <strong>{auditActionLabel(entry.action)}</strong>
                                <span className={styles.muted}>{formatDate(entry.created_at)}</span>
                            </div>
                            <span className={styles.muted}>
                                {"by "}
                                {entry.actor_username !== undefined && entry.actor_username !== "" ? (
                                    <AuthorLink
                                        author={{ username: entry.actor_username, display_name: entry.actor_name }}
                                    />
                                ) : (
                                    entry.actor_name
                                )}
                                {entry.details !== "" && `: ${entry.details}`}
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </>
    );
}

export function AdminUserPage() {
    const { userId = "" } = useParams();
    const { permissions } = useAuth();
    const { user, loading, error } = useAdminUser(userId);
    usePageTitle(user === null ? undefined : `Back office: ${user.username}`);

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

    const sections: readonly MemberSection[] = [
        {
            id: "standing",
            title: "Standing",
            description: "Ban or lock the account, or end every session it has.",
            shown: permissions.includes("ban_user"),
            panel: <StandingPanel user={user} />,
        },
        {
            id: "role",
            title: "Role",
            description: "What they can do as staff. You can only give roles below your own.",
            shown: permissions.includes("manage_roles"),
            panel: <RolePanel key={user.role ?? ""} user={user} />,
        },
        {
            id: "email",
            title: "Email",
            description: "Their email address, and whether it is verified.",
            shown: permissions.includes("manage_user_email") || permissions.includes("set_email_verified"),
            panel: <EmailPanel user={user} />,
        },
        {
            id: "name",
            title: "Display name",
            description: "The name shown on their stories, comments and profile.",
            shown: permissions.includes("manage_user_account"),
            panel: <DisplayNamePanel key={user.display_name} user={user} />,
        },
        {
            id: "password",
            title: "Password",
            description:
                "Sets a new random password and logs them out everywhere. Pass it to them privately; they can change it after logging in.",
            shown: permissions.includes("reset_password"),
            panel: <PasswordPanel user={user} />,
        },
        {
            id: "history",
            title: "History",
            description: "What happened to this account, newest first.",
            shown: permissions.includes("view_audit_log"),
            panel: <UserAuditLog user={user} />,
        },
        {
            id: "delete",
            title: "Delete account",
            description: "Removes the account and everything it owns. This cannot be undone.",
            shown: permissions.includes("delete_any_user"),
            panel: <DeletePanel user={user} />,
        },
    ];
    const shown = sections.filter(section => section.shown);

    return (
        <section className={styles.section} aria-labelledby="member-title">
            <Link to="/admin/users">Back to members</Link>
            <h2 id="member-title">{user.display_name || user.username}</h2>
            <dl className={styles.facts}>
                <dt>Username</dt>
                <dd>@{user.username}</dd>
                <dt>Profile</dt>
                <dd>
                    <AuthorLink author={user} />
                </dd>
                <dt>Role</dt>
                <dd>{roleLabel(user.role)}</dd>
                <dt>Joined</dt>
                <dd>{formatDate(user.created_at)}</dd>
            </dl>
            <div className={styles.settingsForm}>
                <nav aria-label="Member sections" className={styles.settingsIndex}>
                    {shown.map(section => (
                        <a key={section.id} href={`#member-${section.id}`} className={styles.settingsLink}>
                            {section.title}
                        </a>
                    ))}
                </nav>
                <div className={styles.settingsSheets}>
                    {shown.map(section => (
                        <PaperSheet key={section.id} labelledBy={`member-${section.id}`}>
                            <header className={styles.settingsHead}>
                                <h3 id={`member-${section.id}`} className={styles.settingsTitle}>
                                    {section.title}
                                </h3>
                                <p className={styles.muted}>{section.description}</p>
                            </header>
                            <div className={styles.form}>{section.panel}</div>
                        </PaperSheet>
                    ))}
                </div>
            </div>
        </section>
    );
}
