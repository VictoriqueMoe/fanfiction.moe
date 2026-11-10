import { useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { RequestSlipList } from "../../components/library/RequestSlip/RequestSlip";
import { useSuggestion } from "../../hooks/queries/suggestions";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import { SuggestionSlip } from "./SuggestionSlip";
import styles from "./Suggestions.module.css";

export function SuggestionPage() {
    const { id = "" } = useParams();
    const { suggestion, loading, error } = useSuggestion(id);
    usePageTitle("Suggestion");

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (suggestion === null) {
        return error === null ? (
            <p role="status">{loading ? "Loading…" : ""}</p>
        ) : (
            <Banner tone="danger">{errorMessage(error, "The suggestion could not be loaded.")}</Banner>
        );
    }

    return (
        <div className={styles.page}>
            <PageTitle crumbs={[{ to: "/suggestions", label: "Suggestions" }]} title="Suggestion" />
            <RequestSlipList view="cards">
                <SuggestionSlip suggestion={suggestion} linked={false} />
            </RequestSlipList>
        </div>
    );
}
