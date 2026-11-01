import { ButtonLink } from "../../components/Button/ButtonLink";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextAreaField, TextField } from "../../components/FormField/controls";
import styles from "./UniverseCreatePage.module.css";

export function UniverseCreatePage() {
    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Start a universe</h1>
                <p className={styles.lede}>
                    A universe is a world of your own: its overview, lore and characters live here, and every story set
                    in it is listed with it.
                </p>
            </header>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                }}
            >
                <TextField label="Name (required)" required maxLength={120} />
                <TextField label="Tagline" hint="One line that sums the world up." maxLength={200} />
                <TextAreaField
                    label="Overview"
                    hint="What a reader needs to know before they start. You can change it any time."
                    rows={6}
                />
                <Choice
                    type="checkbox"
                    defaultChecked
                    label="Let other writers set stories here and use its characters"
                    hint="You can close it again later. Stories already written stay up."
                />
                <p className={styles.note}>Lore pages and characters can be added once the universe exists.</p>
                <div className={styles.actions}>
                    <Button type="submit" variant="primary" size="large">
                        Create universe
                    </Button>
                    <ButtonLink to="/browse" variant="ghost" size="large">
                        Cancel
                    </ButtonLink>
                </div>
            </form>
        </div>
    );
}
