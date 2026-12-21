package moe.fanfiction.app.gif

import javax.inject.Inject
import javax.inject.Singleton
import moe.fanfiction.app.net.GifApi
import moe.fanfiction.app.net.SiteCalls
import moe.fanfiction.app.net.dto.GifDto
import moe.fanfiction.app.net.dto.GifFavouriteDto

fun asFavourite(gif: GifDto): GifFavouriteDto? {
    (val id, val title, val images) = gif
    val full = images["downsized"] ?: images["original"] ?: return null
    (val url, val width, val height) = images["fixed_width"] ?: full

    return GifFavouriteDto(id, full.url, title, url, width.toIntOrNull() ?: 0, height.toIntOrNull() ?: 0)
}

@Singleton
class GifRepository @Inject constructor(private val api: GifApi, private val calls: SiteCalls) {
    suspend fun find(text: String): Result<List<GifFavouriteDto>> =
        calls.call { (if (text.isEmpty()) api.trending() else api.find(text)).data.mapNotNull(::asFavourite) }

    suspend fun favourites(): Result<List<GifFavouriteDto>> = calls.call { api.favourites().data }

    suspend fun keep(gif: GifFavouriteDto, keep: Boolean): Result<Unit> =
        calls.call { if (keep) api.addFavourite(gif) else api.removeFavourite(gif.giphyId) }
}
