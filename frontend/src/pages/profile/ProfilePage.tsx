import { useState } from "react";
import { Navigate, Outlet } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { Polaroid } from "../../components/library/Polaroid/Polaroid";
import { Tape } from "../../components/library/Tape/Tape";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { type SectionLink, SectionNav } from "../../components/SectionNav/SectionNav";
import {
    formatDOBWithAge,
    identityLine,
    memberSince,
    PROFILE_TABS,
    profileHref,
    profileLinks,
} from "../../domain/profile";
import { roleLabel } from "../../domain/roles";
import { authorName, counted, countFormat } from "../../domain/works";
import { useMemberProfile } from "../../hooks/useMemberProfile";
import type { UserProfile } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import { MemberActions } from "./MemberActions";
import styles from "./ProfilePage.module.css";

function ProfileBanner({ profile }: { profile: UserProfile }) {
    return (
        <div className={styles.banner}>
            <Tape />
            <img
                src={profile.banner_url}
                alt=""
                className={styles.bannerImage}
                style={{ objectPosition: `50% ${profile.banner_position}%` }}
            />
            <Tape />
        </div>
    );
}

function MemberCard({ profile, isSelf }: { profile: UserProfile; isSelf: boolean }) {
    const name = authorName(profile);
    const identity = identityLine(profile);
    const since = memberSince(profile.created_at);
    const [now] = useState(() => new Date());

    return (
        <section aria-labelledby="member-card" className={styles.card}>
            <p aria-hidden="true" className={styles.cardMark}>
                {profile.role === undefined || profile.role === "" ? "Member" : roleLabel(profile.role)}
            </p>
            <div className={styles.identity}>
                {profile.avatar_url !== undefined && profile.avatar_url !== "" ? (
                    <Polaroid src={profile.avatar_url} fastener="tape" className={styles.avatar} />
                ) : (
                    <span aria-hidden="true" className={styles.initial}>
                        {name.slice(0, 1).toUpperCase()}
                    </span>
                )}
                <div id="member-card" className={styles.who}>
                    <PageTitle
                        title={<span dir="auto">{name}</span>}
                        lede={
                            <>
                                @{profile.username}
                                {identity !== "" && (
                                    <span dir="auto" className={styles.pronouns}>
                                        {" "}
                                        · {identity}
                                    </span>
                                )}
                            </>
                        }
                    />
                </div>
            </div>
            <dl className={styles.facts}>
                {since !== "" && (
                    <div>
                        <dt>Member since</dt>
                        <dd>{since}</dd>
                    </div>
                )}
                {profile.dob !== undefined && profile.dob !== "" && (
                    <div>
                        <dt>Born</dt>
                        <dd>{formatDOBWithAge(profile.dob, now)}</dd>
                    </div>
                )}
                <div>
                    <dt>Followed by</dt>
                    <dd>{counted(profile.stats.follower_count, "reader", "readers")}</dd>
                </div>
                {profile.banned === true && (
                    <div>
                        <dt>Account</dt>
                        <dd>Banned</dd>
                    </div>
                )}
            </dl>
            <MemberActions profile={profile} isSelf={isSelf} />
        </section>
    );
}

function MemberBoard({ profile, isSelf }: { profile: UserProfile; isSelf: boolean }) {
    const name = authorName(profile);
    const links = profileLinks(profile);
    const bio = profile.bio.trim();

    return (
        <aside aria-label={`About ${name}`} className={styles.board}>
            <TapedNote tone="butter">
                <h2 className={styles.noteTitle}>About {name}</h2>
                {bio === "" ? (
                    <p className={styles.quiet}>
                        {isSelf
                            ? "Nothing here yet. Write a few lines about yourself in your profile settings."
                            : "No introduction yet."}
                    </p>
                ) : (
                    bio.split(/\n{2,}/).map(paragraph => (
                        <p key={paragraph} dir="auto" className={styles.bio}>
                            {paragraph}
                        </p>
                    ))
                )}
            </TapedNote>
            {links.length > 0 && (
                <TapedNote tone="mint">
                    <h2 className={styles.noteTitle}>Find {name} elsewhere</h2>
                    <dl className={styles.links}>
                        {links.map(link => (
                            <div key={link.label}>
                                <dt>{link.label}</dt>
                                <dd>
                                    {link.href === null ? (
                                        <span dir="auto">{link.text}</span>
                                    ) : (
                                        <a
                                            href={link.href}
                                            rel="me noopener noreferrer nofollow"
                                            target="_blank"
                                            dir="auto"
                                        >
                                            {link.text}
                                        </a>
                                    )}
                                </dd>
                            </div>
                        ))}
                    </dl>
                </TapedNote>
            )}
        </aside>
    );
}

export function ProfilePage() {
    const { profile, loading, error, missing, isSelf } = useMemberProfile();

    if (missing) {
        return <NotFoundPage />;
    }

    if (profile === null) {
        return (
            <div className={styles.page}>
                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "This profile could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
                <Outlet />
            </div>
        );
    }

    const links: SectionLink[] = PROFILE_TABS.map(info => ({
        to: profileHref(profile.username, info.tab),
        label: `${info.label} (${countFormat.format(profile.stats[info.stat])})`,
    }));

    return (
        <div className={styles.page}>
            {profile.banner_url !== "" && <ProfileBanner profile={profile} />}
            <div className={styles.desk}>
                <MemberCard profile={profile} isSelf={isSelf} />
                <MemberBoard profile={profile} isSelf={isSelf} />
            </div>
            <SectionNav label={`${authorName(profile)}'s shelves`} links={links} />
            <Outlet />
        </div>
    );
}

export function ProfileIndex() {
    const { profile, isSelf } = useMemberProfile();

    if (profile === null) {
        return null;
    }

    const tab = isSelf && profile.private !== undefined ? profile.private.default_profile_tab : "stories";

    return <Navigate to={profileHref(profile.username, tab)} replace />;
}
