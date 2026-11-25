import { HeldOutlet } from "../../components/HeldOutlet/HeldOutlet";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { type SectionLink, SectionNav } from "../../components/SectionNav/SectionNav";
import { profileHref } from "../../domain/profile";
import { useProfile } from "../../hooks/queries/profile";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import { BackupSection } from "./BackupSection";
import { DeleteAccountSection } from "./DeleteAccountSection";
import { EmailSection } from "./EmailSection";
import { PasswordSection } from "./PasswordSection";
import { PictureSection } from "./PictureSection";
import { ProfileSection } from "./ProfileSection";
import { TwoFactorSection } from "./TwoFactorSection";
import styles from "./AccountPage.module.css";

const SECTIONS: readonly SectionLink[] = [
    { to: "/account", label: "Profile", end: true },
    { to: "/account/sign-in", label: "Sign-in and security" },
    { to: "/account/data", label: "Your data" },
];

function useOwnProfile() {
    const { user } = useAuth();

    return useProfile(user?.username ?? "");
}

export function AccountPage() {
    const { user } = useAuth();

    return (
        <div className={styles.page}>
            <PageTitle
                title="Your account"
                lede={user === null ? undefined : `Logged in as ${user.username}.`}
                actions={
                    user === null ? undefined : (
                        <ButtonLink to={profileHref(user.username)}>See your profile</ButtonLink>
                    )
                }
            />
            <SectionNav label="Account" links={SECTIONS} />
            <HeldOutlet />
        </div>
    );
}

export function AccountProfile() {
    usePageTitle("Your account: Profile");
    const { profile, loading, error } = useOwnProfile();

    return (
        <div className={styles.sheets}>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "Your profile could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading…</p>}
            {profile !== null && (
                <>
                    <ProfileSection key={profile.id} profile={profile} />
                    <PictureSection key={`${profile.id}-${profile.banner_position}`} profile={profile} />
                </>
            )}
        </div>
    );
}

export function AccountSignIn() {
    usePageTitle("Your account: Sign-in and security");
    const { profile } = useOwnProfile();

    return (
        <div className={styles.sheets}>
            <EmailSection address={profile?.email ?? ""} />
            <PasswordSection />
            <TwoFactorSection />
        </div>
    );
}

export function AccountData() {
    usePageTitle("Your account: Your data");

    return (
        <div className={styles.sheets}>
            <BackupSection />
            <DeleteAccountSection />
        </div>
    );
}
