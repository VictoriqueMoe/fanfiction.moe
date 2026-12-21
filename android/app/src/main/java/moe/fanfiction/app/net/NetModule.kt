package moe.fanfiction.app.net

import android.content.Context
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import java.io.File
import java.util.concurrent.TimeUnit
import javax.inject.Singleton
import moe.fanfiction.app.BuildConfig
import okhttp3.Dns
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import retrofit2.create

private const val IMPORTS = "/imports"
private const val NO_TIMEOUT = 0

@Module
@InstallIn(SingletonComponent::class)
object NetModule {
    private val emulatorDns = Dns { name -> Dns.SYSTEM.lookup(if (name == "localhost") "10.0.2.2" else name) }

    @Provides
    @Singleton
    fun client(@ApplicationContext context: Context, languages: ReaderLanguages): OkHttpClient {
        val vault = KeystoreSeal("cookies")
        val cookies = CookieStore(
            file = File(context.noBackupFilesDir, "cookies.sealed"),
            unsealed = File(context.noBackupFilesDir, "cookies.json"),
            seal = vault::seal,
            open = vault::open,
            now = System::currentTimeMillis,
        )

        return OkHttpClient.Builder()
            .dns(if (BuildConfig.DEBUG) emulatorDns else Dns.SYSTEM)
            .cookieJar(cookies)
            .addInterceptor { chain ->
                val request = withSiteHeaders(chain.request(), BuildConfig.BASE_URL, BuildConfig.VERSION_NAME, languages.chosen.value)
                val patient = if (request.url.encodedPath.endsWith(IMPORTS)) chain.withReadTimeout(NO_TIMEOUT, TimeUnit.MILLISECONDS) else chain

                patient.proceed(request)
            }
            .build()
    }

    @Provides
    @Singleton
    fun retrofit(client: OkHttpClient): Retrofit =
        Retrofit.Builder()
            .baseUrl("${BuildConfig.BASE_URL}/api/v1/")
            .client(client)
            .addConverterFactory(siteJson.asConverterFactory("application/json".toMediaType()))
            .build()

    @Provides
    @Singleton
    fun accountApi(retrofit: Retrofit): AccountApi = retrofit.create()

    @Provides
    @Singleton
    fun siteApi(retrofit: Retrofit): SiteApi = retrofit.create()

    @Provides
    @Singleton
    fun storyApi(retrofit: Retrofit): StoryApi = retrofit.create()

    @Provides
    @Singleton
    fun notificationApi(retrofit: Retrofit): NotificationApi = retrofit.create()

    @Provides
    @Singleton
    fun browseApi(retrofit: Retrofit): BrowseApi = retrofit.create()

    @Provides
    @Singleton
    fun followApi(retrofit: Retrofit): FollowApi = retrofit.create()

    @Provides
    @Singleton
    fun shelfApi(retrofit: Retrofit): ShelfApi = retrofit.create()

    @Provides
    @Singleton
    fun peopleApi(retrofit: Retrofit): PeopleApi = retrofit.create()

    @Provides
    @Singleton
    fun worldApi(retrofit: Retrofit): WorldApi = retrofit.create()

    @Provides
    @Singleton
    fun commentApi(retrofit: Retrofit): CommentApi = retrofit.create()

    @Provides
    @Singleton
    fun gifApi(retrofit: Retrofit): GifApi = retrofit.create()

    @Provides
    @Singleton
    fun downloadApi(retrofit: Retrofit): DownloadApi = retrofit.create()

    @Provides
    @Singleton
    fun lettersApi(retrofit: Retrofit): LettersApi = retrofit.create()

    @Provides
    @Singleton
    fun helpApi(retrofit: Retrofit): HelpApi = retrofit.create()

    @Provides
    @Singleton
    fun suggestionApi(retrofit: Retrofit): SuggestionApi = retrofit.create()

    @Provides
    @Singleton
    fun writeApi(retrofit: Retrofit): WriteApi = retrofit.create()

    @Provides
    @Singleton
    fun staffApi(retrofit: Retrofit): StaffApi = retrofit.create()
}
