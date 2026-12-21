import { ButtonLink } from "../../components/Button/ButtonLink";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { TextLink } from "../../components/TextLink/TextLink";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import styles from "./AppPage.module.css";

export function AppPage() {
    const { app_download_url: downloadUrl, app_latest_version: version } = useSiteInfo();
    usePageTitle("Android app");

    return (
        <div className={styles.page}>
            <PageTitle
                title="Android app"
                lede="Everything on the site, in an app for your phone. It is free and has no adverts."
                actions={
                    downloadUrl !== "" && (
                        <ButtonLink to={downloadUrl} variant="primary" size="large">
                            Download the app
                        </ButtonLink>
                    )
                }
            />
            {downloadUrl === "" && <p>The app is not ready to download yet.</p>}
            <div className={styles.layout}>
                <PaperSheet label="About the app">
                    <p className={styles.text}>
                        This app was written in pure Kotlin and is bespoke to the phone, not some lazy conversion of the
                        React web app: a pure, custom Android app.
                    </p>
                    <h2 className={styles.heading}>Sexy stuff it has</h2>
                    <ul className={styles.list}>
                        <li>
                            <strong>Read:</strong> page by page or scrolling, with the same text size, typeface, line
                            spacing and colour settings as the site.
                        </li>
                        <li>
                            <strong>Download stories:</strong> keep a story in the app and read it with no connection.
                            Your downloads are in the Shelf tab. You can also save a story to your phone as an EPUB or
                            HTML file.
                        </li>
                        <li>
                            <strong>Notifications:</strong> get told when a story you follow has a new chapter or
                            someone replies to you, even when the app is closed.
                        </li>
                        <li>
                            <strong>Write:</strong> post and edit your stories, chapters, series, universes and
                            characters. Even if the app closes while you are writing, it is saved locally.
                        </li>
                        <li>
                            <strong>Everything else:</strong> browse and search, bookmarks, comments, kudos, letters and
                            your account settings.
                        </li>
                    </ul>
                    <h2 className={styles.heading}>How to install it</h2>
                    <ol className={styles.list}>
                        <li>Open this page on your phone and press Download the app. It leads to the app on GitHub.</li>
                        <li>
                            Download the file that ends in <code>.apk</code>.
                        </li>
                        <li>
                            Open the file. Android will ask you to allow your browser to install apps, because the app
                            is not on Google Play. Allow it, then press Install.
                        </li>
                        <li>Log in with the same username and password as the site.</li>
                    </ol>
                    <h2 className={styles.heading}>Why not on the app store</h2>
                    <p className={styles.text}>
                        Android now requires you to pay a fee ($25) and hand over your ID to be “verified” in order to
                        add an app to the app store. I do not want to do this, so the alternative (for now) is to
                        sideload apps.
                    </p>
                    <h2 className={styles.heading}>What about iOS</h2>
                    <p className={styles.text}>There are 3 main reasons:</p>
                    <ol className={styles.list}>
                        <li>There is a $99 yearly fee.</li>
                        <li>
                            You MUST use their app store, and outside of the EU they do NOT allow you to sideload apps
                            on Apple devices.
                        </li>
                        <li>I do not know how to code Swift.</li>
                    </ol>
                </PaperSheet>
                <aside aria-label="Before you install" className={styles.side}>
                    <TapedNote tone="butter">
                        <h2 className={styles.noteTitle}>What you need</h2>
                        <p>A phone or tablet with Android 8 or newer.</p>
                        {version !== "" && (
                            <p>The newest version is {version}. The app tells you when there is a newer one.</p>
                        )}
                    </TapedNote>
                    <TapedNote tone="mint">
                        <h2 className={styles.noteTitle}>On an iPhone?</h2>
                        <p>
                            There is no iPhone app. In Safari, press Share, then Add to Home Screen, and the site opens
                            full screen like an app.
                        </p>
                    </TapedNote>
                    <TapedNote tone="taro">
                        <h2 className={styles.noteTitle}>Something not working?</h2>
                        <p>
                            Post it in <TextLink to="/suggestions">Suggestions</TextLink>.
                        </p>
                    </TapedNote>
                </aside>
            </div>
        </div>
    );
}
