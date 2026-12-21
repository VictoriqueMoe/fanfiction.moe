package moe.fanfiction.app.write

import androidx.annotation.StringRes
import kotlinx.serialization.Serializable
import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.StoryDetailDto
import moe.fanfiction.app.net.dto.StorySaveDto
import moe.fanfiction.app.net.dto.UserDto
import moe.fanfiction.app.net.dto.NewCharacterDto
import moe.fanfiction.app.net.dto.NewFandomDto
import moe.fanfiction.app.net.dto.PairingChoiceDto
import moe.fanfiction.app.net.dto.CharacterChoiceDto
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Said
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.plainPluralWords
import moe.fanfiction.app.ui.words

const val FAN = "fan"
const val ORIGINAL = "original"
const val NO_FANDOM = "none"
const val UNIVERSE = "universe"
const val MEDIA = "media"
const val NEW_UNIVERSE = "new-universe"
const val DRAFT = "draft"
const val IN_PROGRESS = "in_progress"
const val COMPLETE = "complete"
const val NOT_RATED = "not_rated"
const val NONE_APPLY = "none_apply"
const val ROMANTIC = "romantic"
const val PLATONIC = "platonic"
const val OTHER_KIND = "other"
const val MOST_FANDOMS = 2
const val MOST_CHARACTERS = 20
const val MOST_TAGS = 200
const val TAG_LENGTH = 120
const val MOST_INSPIRATIONS = 5
const val TITLE_LENGTH = 200
const val SUMMARY_LENGTH = 1250
const val NOTES_LENGTH = 5000
const val CHAPTER_BYTES = 2 * 1024 * 1024

private const val NEW_FANDOM = "new-fandom:"
private const val NEW_CHARACTER = "new-character:"

data class Hinted(val value: String, @StringRes val label: Int, @StringRes val hint: Int)

val kindChoices = listOf(
    Hinted(FAN, R.string.write_kind_fan, R.string.write_kind_fan_hint),
    Hinted(ORIGINAL, R.string.write_kind_original, R.string.write_kind_original_hint),
    Hinted(NO_FANDOM, R.string.write_kind_none, R.string.write_kind_none_hint),
)

val ratingChoices = listOf(
    "general" to R.string.write_rating_general,
    "teen" to R.string.write_rating_teen,
    "mature" to R.string.write_rating_mature,
    "explicit" to R.string.write_rating_explicit,
    NOT_RATED to R.string.write_rating_not_rated,
)

val warningChoices = listOf(
    NONE_APPLY to R.string.write_warning_none_apply,
    "choose_not_to_use" to R.string.write_warning_not_used,
    "graphic_violence" to R.string.write_warning_violence,
    "major_character_death" to R.string.write_warning_death,
    "non_con" to R.string.write_warning_non_con,
    "underage" to R.string.write_warning_underage,
)

val statusChoices = listOf(IN_PROGRESS to R.string.write_status_in_progress, COMPLETE to R.string.write_status_complete)

val visibilityChoices = listOf(
    Hinted("public", R.string.write_visible_everyone, R.string.write_visible_everyone_hint),
    Hinted("registered", R.string.write_visible_members, R.string.write_visible_members_hint),
    Hinted("unlisted", R.string.write_visible_link, R.string.write_visible_link_hint),
)

val pairingKinds = listOf(
    ROMANTIC to R.string.write_pairing_kind_romantic,
    PLATONIC to R.string.write_pairing_kind_platonic,
    OTHER_KIND to R.string.write_pairing_kind_other,
)

@Serializable
data class PickedCategory(
    val id: String,
    val name: String,
    val kind: String = MEDIA,
    val mediaType: String? = null,
    val owner: String? = null,
    val isNew: Boolean = false,
    val differentWork: Boolean = false,
)

@Serializable
data class PickedCharacter(
    val id: String,
    val name: String,
    val isOriginal: Boolean = false,
    val fanMade: Boolean = false,
    val categoryId: String = "",
    val isNew: Boolean = false,
)

@Serializable
data class PickedPairing(val kind: String = ROMANTIC, val side: Boolean = false, val members: List<String> = emptyList(), val editing: Boolean = false)

@Serializable
data class PickedInspiration(val id: String, val title: String, val author: String)

@Serializable
data class StoryForm(
    val kind: String = FAN,
    val categories: List<PickedCategory> = emptyList(),
    val universe: PickedCategory? = null,
    val characters: List<PickedCharacter> = emptyList(),
    val pairings: List<PickedPairing> = emptyList(),
    val title: String = "",
    val summary: String = "",
    val notes: String = "",
    val rating: String = "",
    val warnings: List<String> = emptyList(),
    val genres: List<String> = emptyList(),
    val tags: List<String> = emptyList(),
    val language: String = "en",
    val status: String = IN_PROGRESS,
    val isOneshot: Boolean = false,
    val visibility: String = "public",
    val allowDownload: Boolean = false,
    val anonymous: Boolean = false,
    val coverCaption: String = "",
    val inspiredBy: List<PickedInspiration> = emptyList(),
    val chapterTitle: String = "",
    val body: String = "",
    val chapterNotesBefore: String = "",
    val chapterNotesAfter: String = "",
)

data class Carried(val characters: List<PickedCharacter>, val pairings: List<PickedPairing>, val names: List<String>)

fun isNewFandom(category: PickedCategory): Boolean = category.id.startsWith(NEW_FANDOM)

fun isNewCharacter(character: PickedCharacter): Boolean = character.id.startsWith(NEW_CHARACTER)

fun newFandom(name: String, mediaType: String, differentWork: Boolean) = PickedCategory(
    id = "$NEW_FANDOM$mediaType:${name.lowercase()}",
    name = name,
    mediaType = mediaType,
    isNew = true,
    differentWork = differentWork,
)

fun newCharacter(name: String, categoryId: String, isOriginal: Boolean) = PickedCharacter(
    id = "$NEW_CHARACTER$categoryId:${name.lowercase()}",
    name = name,
    isOriginal = isOriginal,
    categoryId = categoryId,
    isNew = !isOriginal,
)

fun homesOf(form: StoryForm): List<PickedCategory> = when (form.kind) {
    FAN -> form.categories
    ORIGINAL -> listOfNotNull(form.universe)
    else -> emptyList()
}

fun characterHomes(form: StoryForm): List<PickedCategory> = homesOf(form).filterNot { it.id == NEW_UNIVERSE }

fun carryCharacters(characters: List<PickedCharacter>, pairings: List<PickedPairing>, homes: List<PickedCategory>): Carried {
    val ids = homes.map { it.id }.toSet()
    val home = homes.firstOrNull()
    val kept = mutableListOf<PickedCharacter>()
    val names = mutableListOf<String>()
    val renamed = mutableMapOf<String, String>()

    for (character in characters) {
        if (character.categoryId.isEmpty() || character.categoryId in ids || home == null) {
            kept += character
            continue
        }

        val moved = newCharacter(character.name, home.id, character.isOriginal)

        renamed[character.id] = moved.id
        if (kept.none { it.id == moved.id }) {
            kept += moved
            names += character.name
        }
    }

    return Carried(kept, pairings.map { pairing -> pairing.copy(members = pairing.members.map { renamed[it] ?: it }.distinct()) }, names)
}

fun withHomes(form: StoryForm, change: StoryForm): Pair<StoryForm, List<String>> {
    (val characters, val pairings, val names) = carryCharacters(change.characters, change.pairings, homesOf(change))

    return change.copy(characters = characters, pairings = pairings) to names.takeIf { homesOf(form) != homesOf(change) }.orEmpty()
}

fun movedWords(names: List<String>, home: String): Words = words(R.string.write_characters_moved, names.joinToString(", "), home)

fun withFandom(form: StoryForm, pick: PickedCategory): StoryForm =
    if (form.categories.size >= MOST_FANDOMS || form.categories.any { it.id == pick.id }) form else form.copy(categories = form.categories + pick)

fun withCharacter(form: StoryForm, pick: PickedCharacter): StoryForm =
    if (form.characters.size >= MOST_CHARACTERS || form.characters.any { it.id == pick.id }) form else form.copy(characters = form.characters + pick)

fun withPairing(form: StoryForm, index: Int, edit: PickedPairing.() -> PickedPairing): StoryForm =
    form.copy(pairings = form.pairings.mapIndexed { at, pairing -> if (at == index) pairing.edit() else pairing.copy(editing = false) })

fun fandomHint(category: PickedCategory, second: Boolean, typeName: Words): Words = Joined(
    listOfNotNull(words(R.string.write_crossover).takeIf { second }, typeName, words(R.string.write_new).takeIf { category.isNew || isNewFandom(category) }),
    ", ",
)

fun characterHint(character: PickedCharacter, homes: List<PickedCategory>): Words = Joined(
    listOfNotNull(
        homes.firstOrNull { it.id == character.categoryId }?.name?.let(::Said),
        words(R.string.write_new).takeIf { character.isNew || isNewCharacter(character) },
    ),
    ", ",
)

fun characterName(character: PickedCharacter): Words = when {
    character.isOriginal -> words(R.string.write_character_oc, character.name)
    character.fanMade -> words(R.string.write_character_fan_made, character.name)
    else -> Said(character.name)
}

fun readersSee(form: StoryForm): Words {
    val paired = form.pairings.filter { it.members.size >= 2 }
    val lines = paired.mapIndexed { index, pairing -> pairingLine(pairing, form.characters, index + 1) }
    val alone = form.characters.filter { character -> paired.none { character.id in it.members } }.map { Said(it.name) }

    return Joined(lines + alone, ", ")
}

fun withKind(form: StoryForm, kind: String): StoryForm =
    if (kind == form.kind) form else form.copy(kind = kind, characters = emptyList(), pairings = emptyList())

fun withWarning(warnings: List<String>, warning: String, on: Boolean): List<String> = when {
    !on -> warnings - warning
    warning == NONE_APPLY -> listOf(NONE_APPLY)
    else -> (warnings - NONE_APPLY + warning).distinct()
}

fun withoutCharacter(form: StoryForm, id: String): StoryForm = form.copy(
    characters = form.characters.filterNot { it.id == id },
    pairings = form.pairings.map { pairing -> pairing.copy(members = pairing.members - id) },
)

fun pairingSign(kind: String): String = when (kind) {
    ROMANTIC -> " × "
    PLATONIC -> " & "
    else -> " + "
}

fun pairingLine(pairing: PickedPairing, characters: List<PickedCharacter>, number: Int): Words {
    val names = pairing.members.mapNotNull { member -> characters.firstOrNull { it.id == member }?.name }

    return if (names.isEmpty()) words(R.string.write_relationship_numbered, number) else Said(names.joinToString(pairingSign(pairing.kind)))
}

fun pairingProblems(pairings: List<PickedPairing>): List<Words> {
    val seen = mutableMapOf<String, Int>()

    return pairings.flatMapIndexed { index, (val kind, val members, val editing) ->
        val number = index + 1
        val key = "$kind:${members.sorted().joinToString(",")}"
        val first = seen[key]
        val count = when {
            members.size < 2 -> words(R.string.write_relationship_needs_second, number)
            first != null -> words(R.string.write_relationship_repeated, number, first)
            else -> null
        }

        if (members.size >= 2 && first == null) {
            seen[key] = number
        }

        listOfNotNull(count, words(R.string.write_relationship_not_done, number).takeIf { editing })
    }
}

fun parseTags(raw: String): List<String> = raw.split(',').map { it.trim().replace(Regex("\\s+"), " ") }.filter { it.isNotEmpty() }.distinctBy { it.lowercase() }

fun withTags(current: List<String>, raw: String): List<String> {
    val seen = current.map { it.lowercase() }.toSet()

    return current + parseTags(raw).filterNot { it.lowercase() in seen }
}

fun textLength(text: String): Int = text.codePointCount(0, text.length)

fun wordsOf(html: String): String = html.replace(Regex("<[^>]*>"), "").trim()

fun storyProblems(form: StoryForm, creating: Boolean, bodyBytes: Int): List<Words> {
    val notes = maxOf(textLength(form.chapterNotesBefore.trim()), textLength(form.chapterNotesAfter.trim()))

    return listOfNotNull(
        words(R.string.write_story_needs_fandom).takeIf { form.kind == FAN && form.categories.isEmpty() },
        words(R.string.write_story_needs_universe).takeIf { form.kind == ORIGINAL && form.universe == null },
        words(R.string.write_story_needs_title).takeIf { form.title.isBlank() },
        words(R.string.write_story_needs_rating).takeIf { form.rating.isEmpty() },
        words(R.string.write_story_needs_warnings).takeIf { form.warnings.isEmpty() },
        plainPluralWords(R.plurals.write_story_too_many_tags, MOST_TAGS).takeIf { form.tags.size > MOST_TAGS },
        plainPluralWords(R.plurals.write_story_tag_too_long, TAG_LENGTH).takeIf { form.tags.any { textLength(it) > TAG_LENGTH } },
        plainPluralWords(R.plurals.write_story_notes_too_long, NOTES_LENGTH).takeIf { creating && notes > NOTES_LENGTH },
        words(R.string.write_story_needs_chapter).takeIf { creating && wordsOf(form.body).isEmpty() },
        words(R.string.write_story_chapter_too_large).takeIf { bodyBytes > CHAPTER_BYTES },
    ) + pairingProblems(form.pairings)
}

fun kindOf(story: StoryDetailDto): String = when {
    story.categories.isEmpty() -> NO_FANDOM
    story.categories.any { it.kind == UNIVERSE } -> ORIGINAL
    else -> FAN
}

fun authorName(author: UserDto?): String = author?.displayName.orEmpty().ifEmpty { author?.username.orEmpty() }

fun formOf(story: StoryDetailDto): StoryForm {
    val universe = story.categories.firstOrNull { it.kind == UNIVERSE }

    return StoryForm(
        kind = kindOf(story),
        categories = story.categories.filter { it.kind == MEDIA || universe == null }.map { (val id, val name, val kind) -> PickedCategory(id, name, kind) },
        universe = universe?.let { (val id, val name, val kind) -> PickedCategory(id, name, kind) },
        characters = story.characters.map { (val id, val name, val isOriginal, val fanMade, val categoryId) ->
            PickedCharacter(id, name, isOriginal, fanMade, categoryId.orEmpty())
        },
        pairings = story.pairings.map { (val kind, val side, val characterIds) -> PickedPairing(kind, side, characterIds) },
        title = story.title,
        summary = story.summary,
        notes = story.notes,
        rating = story.rating,
        warnings = story.warnings,
        genres = story.genres,
        tags = story.tags,
        language = story.language,
        status = if (story.status == COMPLETE) COMPLETE else IN_PROGRESS,
        isOneshot = story.isOneshot,
        visibility = story.visibility,
        allowDownload = story.allowDownload,
        anonymous = story.anonymous,
        coverCaption = story.coverCaption,
        inspiredBy = story.inspiredBy.map {
            PickedInspiration(it.id, it.title, if (it.anonymous) "" else authorName(it.author))
        },
    )
}

fun existingCategoryIds(form: StoryForm): List<String> = when (form.kind) {
    FAN -> form.categories.filterNot(::isNewFandom).map { it.id }
    ORIGINAL -> listOfNotNull(form.universe?.id?.takeIf { it != NEW_UNIVERSE })
    else -> emptyList()
}

fun universeName(form: StoryForm): String = form.universe?.name.orEmpty().trim().ifEmpty { form.title.trim() }

fun storySave(form: StoryForm, categoryIds: List<String>, status: String, creating: Boolean): StorySaveDto {
    val newFandoms = if (form.kind == FAN) form.categories.filter(::isNewFandom) else emptyList()
    val fandomIds = newFandoms.map { it.id }
    val characterIds = form.characters.map { it.id }

    return StorySaveDto(
        title = form.title.trim(),
        summary = form.summary.trim(),
        notes = form.notes.trim(),
        rating = form.rating.ifEmpty { NOT_RATED },
        warnings = form.warnings,
        language = form.language,
        status = status,
        isOneshot = form.isOneshot,
        visibility = form.visibility,
        allowDownload = form.allowDownload,
        anonymous = form.anonymous,
        coverCaption = form.coverCaption,
        categoryIds = categoryIds,
        newFandoms = newFandoms.map { (val name, val mediaType, val differentWork) -> NewFandomDto(name, mediaType.orEmpty(), differentWork) },
        characters = form.characters.map { character ->
            (val id, val name, val isOriginal, val categoryId) = character
            val fandom = fandomIds.indexOf(categoryId)

            if (isNewCharacter(character)) {
                CharacterChoiceDto(
                    new = NewCharacterDto(
                        name = name,
                        isOriginal = isOriginal,
                        categoryId = categoryId.takeIf { fandom == -1 && it.isNotEmpty() },
                        newFandom = fandom.takeIf { it != -1 },
                    ),
                )
            } else {
                CharacterChoiceDto(id = id)
            }
        },
        pairings = form.pairings.map { (val kind, val side, val members) ->
            PairingChoiceDto(kind, side, members.map(characterIds::indexOf).filter { it != -1 })
        },
        genres = form.genres,
        tags = form.tags,
        inspiredByIds = form.inspiredBy.map { it.id },
        body = form.body.takeIf { creating },
        chapterTitle = form.chapterTitle.trim().takeIf { creating },
        chapterNotesBefore = form.chapterNotesBefore.trim().takeIf { creating },
        chapterNotesAfter = form.chapterNotesAfter.trim().takeIf { creating },
    )
}
