import { marked } from "marked";
import { useMemo } from "react";
import { useLocation } from "react-router";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { ChapterBody } from "../../components/ChapterBody/ChapterBody";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { TextLink } from "../../components/TextLink/TextLink";
import { profileHref } from "../../domain/profile";
import { roleLabel } from "../../domain/roles";
import { authorName } from "../../domain/works";
import { useStaff } from "../../hooks/queries/profile";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { LEGAL_DOCUMENTS } from "./legalDocuments";
import styles from "./LegalPage.module.css";

function StaffNote() {
    const { staff } = useStaff();
    const { user } = useAuth();

    if (staff.length === 0) {
        return null;
    }

    return (
        <TapedNote tone="butter">
            <h2 className={styles.noteTitle}>The staff</h2>
            <ul className={styles.staff}>
                {staff.map(member => (
                    <li key={member.id}>
                        <TextLink to={profileHref(member.username)}>
                            <span dir="auto">{authorName(member)}</span>
                        </TextLink>
                        <span className={styles.role}>{roleLabel(member.role)}</span>
                        {user !== null && user.id !== member.id && (
                            <ButtonLink to={`/messages/to/${member.id}`} size="small" variant="ghost">
                                Write a letter
                            </ButtonLink>
                        )}
                    </li>
                ))}
            </ul>
        </TapedNote>
    );
}

export function LegalPage() {
    const { pathname } = useLocation();
    const document = LEGAL_DOCUMENTS.find(candidate => `/${candidate.slug}` === pathname) ?? LEGAL_DOCUMENTS[0];
    const slug = document.slug;
    const html = useMemo(() => marked.parse(document.source, { async: false, gfm: true }), [document.source]);
    usePageTitle(document.title);

    return (
        <div className={styles.page}>
            <PageTitle title={document.title} />
            <div className={styles.layout}>
                <PaperSheet label={document.title} className={styles.sheet}>
                    <div className={styles.prose}>
                        <ChapterBody html={html} />
                    </div>
                </PaperSheet>
                <aside aria-label="More about the library" className={styles.side}>
                    {slug === "about" && <StaffNote />}
                    <TapedNote tone="mint">
                        <h2 className={styles.noteTitle}>More pages</h2>
                        <ul className={styles.documents}>
                            {LEGAL_DOCUMENTS.map(candidate => (
                                <li key={candidate.slug}>
                                    {candidate.slug === slug ? (
                                        <span aria-current="page">{candidate.title}</span>
                                    ) : (
                                        <TextLink to={`/${candidate.slug}`}>{candidate.title}</TextLink>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </TapedNote>
                </aside>
            </div>
        </div>
    );
}
