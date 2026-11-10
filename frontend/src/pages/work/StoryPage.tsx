import { useParams } from "react-router";
import { useWork } from "../../hooks/queries/works";
import { usePageTitle } from "../../hooks/usePageTitle";
import { LibraryStory } from "./LibraryStory";
import { StoryGate } from "./StoryGate";

export function StoryPage() {
    const { workId = "" } = useParams();
    const { work } = useWork(workId);
    usePageTitle(work?.title);

    return <StoryGate workId={workId}>{work => <LibraryStory work={work} />}</StoryGate>;
}
