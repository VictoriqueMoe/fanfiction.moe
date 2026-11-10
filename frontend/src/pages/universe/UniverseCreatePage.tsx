import { useState } from "react";
import { useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { TextAreaField, TextField } from "../../components/FormField/controls";
import { useCreateUniverse } from "../../hooks/mutations/works";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./UniverseCreatePage.module.css";

export function UniverseCreatePage() {
    usePageTitle("Start a universe");
    const navigate = useNavigate();
    const [name, setName] = useState("");
    const [overview, setOverview] = useState("");
    const create = useCreateUniverse();

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Start a universe</h1>
                <p className={styles.lede}>
                    A universe is a world of your own. Every story set in it is listed with it, and you can file
                    original characters in it.
                </p>
            </header>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    create.mutate(
                        { name: name.trim(), overview: overview.trim() },
                        {
                            onSuccess: created => {
                                navigate(`/universes/${created.id}`);
                            },
                        },
                    );
                }}
            >
                <TextField
                    label="Name (required)"
                    maxLength={100}
                    value={name}
                    onChange={event => {
                        setName(event.target.value);
                    }}
                />
                <TextAreaField
                    label="Overview"
                    hint="What a reader needs to know before they start. Up to 5,000 characters."
                    rows={6}
                    maxLength={5000}
                    value={overview}
                    onChange={event => {
                        setOverview(event.target.value);
                    }}
                />
                {create.error !== null && (
                    <Banner tone="danger">{errorMessage(create.error, "The universe could not be created.")}</Banner>
                )}
                <div className={styles.actions}>
                    <Button
                        type="submit"
                        variant="primary"
                        size="large"
                        disabled={name.trim() === "" || create.isPending}
                    >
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
