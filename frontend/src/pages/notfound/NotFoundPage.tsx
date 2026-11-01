import { ButtonLink } from "../../components/Button/ButtonLink";
import { StatusPage } from "../../components/StatusPage/StatusPage";

export function NotFoundPage() {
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
