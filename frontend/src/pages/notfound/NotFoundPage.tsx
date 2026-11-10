import { ButtonLink } from "../../components/Button/ButtonLink";
import { StatusPage } from "../../components/StatusPage/StatusPage";
import { usePageTitle } from "../../hooks/usePageTitle";

export function NotFoundPage() {
    usePageTitle("Page not found");

    return (
        <StatusPage
            title="Page not found"
            actions={
                <>
                    <ButtonLink to="/browse" variant="primary">
                        Browse stories
                    </ButtonLink>
                    <ButtonLink to="/">Back to the front page</ButtonLink>
                </>
            }
        >
            <p>The link may be mistyped, or the story may have been deleted or locked to members.</p>
        </StatusPage>
    );
}
