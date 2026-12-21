package moe.fanfiction.app.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.SheetValue
import androidx.compose.material3.Text
import androidx.compose.material3.rememberBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import moe.fanfiction.app.R

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SiteSheet(
    title: String,
    onClose: () -> Unit,
    foot: (@Composable () -> Unit)? = null,
    mayClose: (() -> Boolean)? = null,
    scrolls: Boolean = true,
    content: @Composable ColumnScope.() -> Unit,
) {
    (val paper, val ink) = Site.colours
    val allowed by rememberUpdatedState(mayClose)

    fun close() {
        if (allowed?.invoke() != false) {
            onClose()
        }
    }

    ModalBottomSheet(
        onDismissRequest = ::close,
        sheetState = rememberBottomSheetState(
            initialValue = SheetValue.Hidden,
            enabledValues = setOf(SheetValue.Hidden, SheetValue.Expanded),
            confirmValueChange = { it != SheetValue.Hidden || allowed?.invoke() != false },
        ),
        sheetGesturesEnabled = mayClose == null,
        shape = RoundedCornerShape(topStart = 18.dp, topEnd = 18.dp),
        containerColor = paper,
        contentColor = ink,
        tonalElevation = 0.dp,
        dragHandle = null,
    ) {
        FlowRow(
            horizontalArrangement = Arrangement.SpaceBetween,
            itemVerticalAlignment = Alignment.CenterVertically,
            modifier = Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 8.dp),
        ) {
            Text(title, style = SiteText.title, modifier = Modifier.semantics { heading() })
            SiteButton(stringResource(R.string.close), ::close, primary = false)
        }
        Column(
            verticalArrangement = Arrangement.spacedBy(10.dp),
            modifier = Modifier
                .weight(1f, fill = false)
                .then(if (scrolls) Modifier.verticalScroll(rememberScrollState()) else Modifier)
                .padding(start = 16.dp, end = 16.dp, top = 2.dp, bottom = 16.dp),
            content = content,
        )
        if (foot != null) {
            Column(Modifier.fillMaxWidth().padding(start = 16.dp, end = 19.dp, top = 4.dp, bottom = 16.dp)) {
                foot()
            }
        }
    }
}
