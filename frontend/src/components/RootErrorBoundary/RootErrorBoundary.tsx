import { Component, type ReactNode } from "react";
import { Button } from "../Button/Button";
import { StatusPage } from "../StatusPage/StatusPage";

type RootErrorBoundaryProps = {
    children: ReactNode;
};

type RootErrorBoundaryState = {
    failed: boolean;
    detail: string;
};

const INTACT: RootErrorBoundaryState = { failed: false, detail: "" };

function detailOf(error: unknown): string {
    if (error instanceof Error) {
        return error.message === "" ? error.name : `${error.name}: ${error.message}`;
    }

    if (typeof error === "string") {
        return error;
    }

    return "";
}

export class RootErrorBoundary extends Component<RootErrorBoundaryProps, RootErrorBoundaryState> {
    state: RootErrorBoundaryState = INTACT;

    static getDerivedStateFromError(error: unknown): RootErrorBoundaryState {
        return { failed: true, detail: detailOf(error) };
    }

    render(): ReactNode {
        if (!this.state.failed) {
            return this.props.children;
        }

        return (
            <StatusPage
                standalone
                title="Something went wrong"
                actions={
                    <>
                        <Button
                            variant="primary"
                            onClick={() => {
                                this.setState(INTACT);
                            }}
                        >
                            Try again
                        </Button>
                        <Button
                            onClick={() => {
                                window.location.reload();
                            }}
                        >
                            Reload the page
                        </Button>
                    </>
                }
            >
                <p>
                    fanfiction.moe hit a problem while drawing this page. Try again first. Reload the page only if it
                    will not come back.
                </p>
                {this.state.detail !== "" && <p dir="auto">{this.state.detail}</p>}
            </StatusPage>
        );
    }
}
