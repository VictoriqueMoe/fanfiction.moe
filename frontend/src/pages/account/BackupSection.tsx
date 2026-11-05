import { ButtonLink } from "../../components/Button/ButtonLink";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { useBackupDownload } from "../../hooks/queries/downloads";
import styles from "./AccountPage.module.css";

export function BackupSection() {
    const backup = useBackupDownload();

    return (
        <PaperSheet labelledBy="backup-title">
            <h2 id="backup-title" className={styles.sheetTitle}>
                Your backup
            </h2>
            <p>
                One file with every story you have written here, drafts included, with each chapter and cover. Keep it
                somewhere safe: importing it, here or on a new account, brings the stories back as drafts.
            </p>
            <div className={styles.actions}>
                <ButtonLink to={backup.href} reloadDocument>
                    {backup.label}
                </ButtonLink>
                <ButtonLink to="/stories/import" variant="ghost">
                    Restore from a backup
                </ButtonLink>
            </div>
        </PaperSheet>
    );
}
