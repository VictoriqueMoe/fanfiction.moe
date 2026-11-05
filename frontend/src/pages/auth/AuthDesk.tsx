import type { ReactNode } from "react";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import styles from "./AuthPage.module.css";

export type AuthDeskProps = {
    title: string;
    lede?: ReactNode;
    children: ReactNode;
};

export function AuthDesk({ title, lede, children }: AuthDeskProps) {
    return (
        <div className={styles.desk}>
            <div className={styles.card}>
                <p aria-hidden="true" className={styles.cardMark}>
                    Library card
                </p>
                <PageTitle title={title} lede={lede} />
                {children}
            </div>
            <aside aria-label="About library cards" className={styles.board}>
                <TapedNote tone="butter">
                    <h2 className={styles.noteTitle}>A library card lets you</h2>
                    <ul className={styles.noteList}>
                        <li>post stories and build your own universes</li>
                        <li>leave comments for the people who wrote them</li>
                        <li>keep a card of everything you are reading</li>
                        <li>read stories shared with members only</li>
                    </ul>
                </TapedNote>
                <TapedNote tone="mint">
                    <h2 className={styles.noteTitle}>Nobody scrapes this library</h2>
                    <p>
                        AI crawlers are turned away at the door, and there is no quick way to copy the whole archive.
                        Your stories stay yours.
                    </p>
                </TapedNote>
            </aside>
        </div>
    );
}
