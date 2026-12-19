package moe.fanfiction.app.offline

import android.content.ContentResolver
import android.content.Context
import androidx.room3.Dao
import androidx.room3.Database
import androidx.room3.Entity
import androidx.room3.PrimaryKey
import androidx.room3.Query
import androidx.room3.Room
import androidx.room3.RoomDatabase
import androidx.room3.Upsert
import androidx.sqlite.driver.AndroidSQLiteDriver
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import java.io.File
import java.time.Clock
import javax.inject.Singleton
import kotlinx.coroutines.flow.Flow

@Entity(tableName = "downloads")
data class DownloadRow(
    @PrimaryKey val storyId: String,
    val story: String,
    val editedAt: String,
    val visibility: String,
    val notice: String,
    val folder: String,
    val bytes: Long,
    val downloadedAt: Long,
    val changed: Boolean,
)

@Entity(tableName = "places", primaryKeys = ["storyId", "memberId"])
data class PlaceRow(
    val storyId: String,
    val memberId: String,
    val chapterId: String,
    val chapterNumber: Int,
    val readThrough: Int,
    val unsentPlace: Boolean,
    val unsentRead: String,
)

@Dao
interface OfflineDao {
    @Query("SELECT * FROM downloads ORDER BY downloadedAt DESC")
    fun downloads(): Flow<List<DownloadRow>>

    @Query("SELECT * FROM downloads WHERE storyId = :storyId")
    fun watch(storyId: String): Flow<DownloadRow?>

    @Query("SELECT * FROM downloads WHERE storyId = :storyId")
    suspend fun download(storyId: String): DownloadRow?

    @Query("SELECT * FROM downloads WHERE visibility = :visibility")
    suspend fun withVisibility(visibility: String): List<DownloadRow>

    @Upsert
    suspend fun save(row: DownloadRow)

    @Query("DELETE FROM downloads WHERE storyId = :storyId")
    suspend fun remove(storyId: String)

    @Query("SELECT * FROM places WHERE memberId = :memberId")
    fun places(memberId: String): Flow<List<PlaceRow>>

    @Query("SELECT * FROM places WHERE storyId = :storyId AND memberId = :memberId")
    suspend fun place(storyId: String, memberId: String): PlaceRow?

    @Query("SELECT * FROM places WHERE memberId = :memberId AND (unsentPlace OR unsentRead != '')")
    suspend fun unsent(memberId: String): List<PlaceRow>

    @Upsert
    suspend fun save(place: PlaceRow)

    @Query("DELETE FROM places WHERE storyId = :storyId AND memberId = :memberId")
    suspend fun forget(storyId: String, memberId: String)

    @Query("DELETE FROM places WHERE storyId = :storyId AND NOT unsentPlace AND unsentRead = ''")
    suspend fun forgetSent(storyId: String)
}

@Database(entities = [DownloadRow::class, PlaceRow::class], version = 1)
abstract class OfflineDatabase : RoomDatabase() {
    abstract fun offline(): OfflineDao
}

@Module
@InstallIn(SingletonComponent::class)
object OfflineModule {
    @Provides
    @Singleton
    fun database(@ApplicationContext context: Context): OfflineDatabase =
        Room.databaseBuilder<OfflineDatabase>(context, "offline.db").setDriver(AndroidSQLiteDriver()).build()

    @Provides
    @Singleton
    fun offline(database: OfflineDatabase): OfflineDao = database.offline()

    @Provides
    @Singleton
    fun folder(@ApplicationContext context: Context): DownloadFolder =
        DownloadFolder(File(context.filesDir, "downloads"), File(context.cacheDir, "exports"))

    @Provides
    fun clock(): Clock = Clock.systemUTC()

    @Provides
    fun resolver(@ApplicationContext context: Context): ContentResolver = context.contentResolver
}
