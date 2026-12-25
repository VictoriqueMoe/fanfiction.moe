package moe.fanfiction.app.net.dto

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ProfileStatsDto(
    @SerialName("story_count") val storyCount: Int = 0,
    @SerialName("series_count") val seriesCount: Int = 0,
    @SerialName("bookmark_count") val bookmarkCount: Int = 0,
    @SerialName("universe_count") val universeCount: Int = 0,
    @SerialName("follower_count") val followerCount: Int = 0,
)

@Serializable
data class ProfileDto(
    val id: String = "",
    val username: String = "",
    @SerialName("display_name") val displayName: String = "",
    @SerialName("avatar_url") val avatarUrl: String? = null,
    val role: String = "",
    @SerialName("created_at") val createdAt: String = "",
    val banned: Boolean = false,
    val bio: String = "",
    @SerialName("banner_url") val bannerUrl: String = "",
    @SerialName("banner_position") val bannerPosition: Float = 50f,
    val gender: String = "",
    @SerialName("pronoun_subject") val pronounSubject: String = "",
    @SerialName("pronoun_possessive") val pronounPossessive: String = "",
    @SerialName("social_twitter") val socialTwitter: String = "",
    @SerialName("social_discord") val socialDiscord: String = "",
    @SerialName("social_tumblr") val socialTumblr: String = "",
    @SerialName("social_github") val socialGithub: String = "",
    @SerialName("social_bluesky") val socialBluesky: String = "",
    @SerialName("social_fediverse") val socialFediverse: String = "",
    val website: String = "",
    @SerialName("dms_from") val dmsFrom: String = "",
    val email: String = "",
    @SerialName("email_public") val emailPublic: Boolean = false,
    val dob: String = "",
    @SerialName("dob_public") val dobPublic: Boolean = false,
    val stats: ProfileStatsDto = ProfileStatsDto(),
    val private: PrivateDto? = null,
)

@Serializable
data class BlockStatusDto(val blocking: Boolean = false)

@Serializable
data class ReportDto(
    @SerialName("target_type") val targetType: String,
    @SerialName("target_id") val targetId: String,
    @SerialName("context_id") val contextId: String? = null,
    val reason: String,
)

@Serializable
data class ReportedDto(val reported: Boolean = true)

@Serializable
data class RelationshipDto(
    val id: String = "",
    val name: String = "",
    val label: String = "",
    val direction: String = "",
)

@Serializable
data class CharacterProfileDto(
    val id: String = "",
    @SerialName("category_id") val categoryId: String? = null,
    val name: String = "",
    @SerialName("is_original") val isOriginal: Boolean = false,
    @SerialName("fan_made") val fanMade: Boolean = false,
    val owner: UserDto? = null,
    val aliases: List<String> = emptyList(),
    val description: String = "",
    @SerialName("image_url") val imageUrl: String = "",
    @SerialName("is_open") val isOpen: Boolean = false,
    val backstory: String = "",
    @SerialName("image_credit") val imageCredit: String = "",
    @SerialName("image_source_url") val imageSourceUrl: String = "",
    val relationships: List<RelationshipDto> = emptyList(),
    @SerialName("can_edit") val canEdit: Boolean = false,
    @SerialName("can_delete") val canDelete: Boolean = false,
    @SerialName("can_make_canon") val canMakeCanon: Boolean = false,
    @SerialName("details_loading") val detailsLoading: Boolean = false,
)

@Serializable
data class PairingRowDto(
    @SerialName("partner_id") val partnerId: String = "",
    @SerialName("partner_name") val partnerName: String = "",
    val kind: String = "",
    @SerialName("story_count") val storyCount: Int = 0,
    @SerialName("hidden_count") val hiddenCount: Int = 0,
    @SerialName("pairing_id") val pairingId: String? = null,
    val following: Boolean = false,
)

@Serializable
data class PairingListDto(val pairings: List<PairingRowDto> = emptyList(), val total: Int = 0)

@Serializable
data class PairingKindDto(val kind: String)

@Serializable
data class CharacterEventDto(@SerialName("character_id") val characterId: String = "")

@Serializable
data class FandomEventDto(@SerialName("category_id") val fandomId: String = "")
