package moe.fanfiction.app.world

import moe.fanfiction.app.net.dto.AnnouncementDto
import moe.fanfiction.app.net.dto.CharacterProfileDto
import moe.fanfiction.app.net.dto.FandomDto
import moe.fanfiction.app.net.dto.RelationshipDto
import moe.fanfiction.app.net.dto.SeriesDto
import moe.fanfiction.app.net.dto.UniverseRowDto
import moe.fanfiction.app.paging.countOf
import moe.fanfiction.app.paging.hiddenWords
import moe.fanfiction.app.paging.storiesShown
import moe.fanfiction.app.story.Word
import moe.fanfiction.app.story.shortDay
import moe.fanfiction.app.story.writerName

private const val UNIVERSE = "universe"

fun fandomPath(fandom: FandomDto): String = if (fandom.kind == UNIVERSE) "/universes/${fandom.id}/stories" else "/categories/${fandom.id}"

fun originWords(character: CharacterProfileDto): List<Word> {
    (val isOriginal, val fanMade, val owner, val isOpen) = character
    val origin = when {
        fanMade -> listOf(Word("A fan-made character, shared by everyone who writes them."))
        !isOriginal -> listOf(Word("A character from the source."))
        owner == null -> listOf(Word("An original character."))
        else -> listOf(Word("An original character by "), Word(writerName(owner), "/users/${owner.username}"), Word("."))
    }

    return if (isOriginal && !isOpen) origin + Word(" Only their creator writes them.") else origin
}

fun relationshipWords(relationship: RelationshipDto, name: String): List<Word> {
    (val id, val other = name, val label, val direction) = relationship
    val linked = Word(other, "/characters/$id")

    return if (direction == "from") listOf(linked, Word(" is $label $name")) else listOf(Word("$label "), linked)
}

fun partsLine(series: SeriesDto): String {
    (val isComplete, val storyCount, val hiddenCount) = series
    val parts = countOf(storyCount, "part", "parts")
    val shown = if (hiddenCount > 0) "$parts and ${hiddenWords(hiddenCount)}" else parts

    return "$shown, ${if (isComplete) "complete" else "still growing"}"
}

fun universeLine(universe: UniverseRowDto, withOwner: Boolean): String {
    (val owner, val storyCount, val hiddenCount, val characterCount) = universe
    val counts = "${storiesShown(storyCount, hiddenCount)}, ${countOf(characterCount, "character", "characters")}"

    return if (withOwner) "by ${writerName(owner)}. $counts" else counts
}

fun worldWords(universe: FandomDto): List<Word> {
    (val owner, val isOpen) = universe
    val by = if (owner == null) {
        listOf(Word("A world on this site."))
    } else {
        listOf(Word("A world by "), Word(writerName(owner), "/users/${owner.username}"), Word("."))
    }

    return if (isOpen) by else by + Word(" Only its owner writes here.")
}

fun announcedLine(announcement: AnnouncementDto): String {
    (val author, val createdAt, val updatedAt) = announcement
    val by = if (author == null) "A former member of staff" else writerName(author)
    val edited = if (updatedAt > createdAt) ", edited ${shortDay(updatedAt)}" else ""

    return "$by, ${shortDay(createdAt)}$edited"
}
