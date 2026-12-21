package moe.fanfiction.app.world

import moe.fanfiction.app.R
import moe.fanfiction.app.net.dto.AnnouncementDto
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.RelationshipDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.paging.shownAndHidden
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.story.writerName
import moe.fanfiction.app.ui.Joined
import moe.fanfiction.app.ui.Words
import moe.fanfiction.app.ui.pluralWords
import moe.fanfiction.app.ui.words

private const val UNIVERSE = "universe"

fun fandomPath(fandom: FandomDto): String = if (fandom.kind == UNIVERSE) "/universes/${fandom.id}/stories" else "/categories/${fandom.id}"

fun originWords(character: CharacterProfileDto): List<Word> {
    (val isOriginal, val fanMade, val owner, val isOpen) = character
    val origin = when {
        fanMade -> listOf(Word(words(R.string.world_origin_fan_made)))
        !isOriginal -> listOf(Word(words(R.string.world_origin_source)))
        owner == null -> listOf(Word(words(R.string.world_origin_original)))
        else -> listOf(Word(words(R.string.world_origin_original_by)), Word(writerName(owner), "/users/${owner.username}"), Word(words(R.string.world_sentence_end)))
    }

    return if (isOriginal && !isOpen) origin + Word(words(R.string.world_origin_closed)) else origin
}

fun relationshipWords(relationship: RelationshipDto, name: String): List<Word> {
    (val id, val other = name, val label, val direction) = relationship
    val linked = Word(other, "/characters/$id")

    return if (direction == "from") listOf(linked, Word(words(R.string.world_relationship_from, label, name))) else listOf(Word("$label "), linked)
}

fun partsLine(series: SeriesDto): Words {
    (val isComplete, val storyCount, val hiddenCount) = series
    val shown = shownAndHidden(pluralWords(R.plurals.world_parts, storyCount), hiddenCount)

    return words(if (isComplete) R.string.world_parts_complete else R.string.world_parts_growing, shown)
}

fun universeLine(universe: UniverseRowDto, withOwner: Boolean): Words {
    (val owner, val storyCount, val hiddenCount, val characterCount) = universe
    val counts = Joined(listOf(shownAndHidden(pluralWords(R.plurals.stories, storyCount), hiddenCount), pluralWords(R.plurals.characters, characterCount)), ", ")

    return if (withOwner) words(R.string.world_universe_by, writerName(owner), counts) else counts
}

fun worldWords(universe: FandomDto): List<Word> {
    (val owner, val isOpen) = universe
    val by = if (owner == null) {
        listOf(Word(words(R.string.world_on_this_site)))
    } else {
        listOf(Word(words(R.string.world_a_world_by)), Word(writerName(owner), "/users/${owner.username}"), Word(words(R.string.world_sentence_end)))
    }

    return if (isOpen) by else by + Word(words(R.string.world_closed))
}

fun announcedLine(announcement: AnnouncementDto): Words {
    (val author, val createdAt, val updatedAt) = announcement
    val by = if (author == null) words(R.string.world_former_staff) else writerName(author)

    return if (updatedAt > createdAt) {
        words(R.string.world_announced_edited, by, shortDay(createdAt), shortDay(updatedAt))
    } else {
        words(R.string.world_announced, by, shortDay(createdAt))
    }
}
