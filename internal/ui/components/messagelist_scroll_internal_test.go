package components

import (
	"fmt"
	"strings"
	"testing"
	"time"

	xansi "github.com/charmbracelet/x/ansi"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tallMessage is a plain message of lines rows, taller than a viewport of 20.
func tallMessage(id int, lines int) domain.Message {
	text := strings.TrimRight(strings.Repeat("tall line\n", lines), "\n")
	return domain.Message{ID: id, ChatID: 1, Text: text, Date: time.Now()}
}

func viewLines(ml *MessageList) []string {
	return strings.Split(xansi.Strip(ml.View()), "\n")
}

// A list opens with a date separator as its first item; the messages follow,
// so the first message is item 1.
const firstMessage = 1

// Scrolling up into a message taller than the pane shifts what is on screen by
// the two rows that enter, the message's last line and its border, as it does
// for a short message. It used to jump a whole pane up, to the bottom of the
// tall message.
func TestScrollUp_IntoTallMessageShiftsByTwoRows(t *testing.T) {
	msgs := []domain.Message{tallMessage(1, 40)}
	for id := 2; id <= 15; id++ {
		msgs = append(msgs, domain.Message{ID: id, ChatID: 1, Text: fmt.Sprintf("TAIL-%d", id), Date: time.Now()})
	}
	ml := NewMessageList(20, 80)
	ml.SetMessages(msgs)
	require.Greater(t, ml.itemHeight(firstMessage), ml.viewHeight, "the first message is taller than the pane")

	// Scroll up until the message after the tall one sits at the top row.
	for ml.viewStart > firstMessage+1 || (ml.viewStart == firstMessage+1 && ml.lineOffset > 0) {
		ml.ScrollUp()
	}
	require.Equal(t, firstMessage+1, ml.viewStart)
	require.Equal(t, 0, ml.lineOffset)
	before := viewLines(ml)
	require.Len(t, before, 20)

	ml.ScrollUp()
	assert.Equal(t, firstMessage, ml.viewStart)
	assert.Equal(t, ml.itemHeight(firstMessage)-2, ml.lineOffset)
	after := viewLines(ml)
	require.Len(t, after, 20)
	assert.Contains(t, after[0], "tall line", "the last content row of the tall message")
	assert.Contains(t, after[2], "╭")
	assert.Equal(t, before[0], after[2], "what was on screen moves down by the two rows that entered")
	assert.Equal(t, before[1], after[3])

	// Scrolling back down one step undoes it.
	ml.ScrollDown()
	assert.Equal(t, firstMessage+1, ml.viewStart)
	assert.Equal(t, 0, ml.lineOffset)
	assert.Equal(t, before, viewLines(ml))
}

// The same holds when the tall message arrives by prepending, as older history
// does: the frame on screen stays until the reader scrolls into it.
func TestScrollUp_IntoPrependedTallMessageShiftsByTwoRows(t *testing.T) {
	var tail []domain.Message
	for id := 10; id <= 21; id++ {
		tail = append(tail, domain.Message{ID: id, ChatID: 1, Text: fmt.Sprintf("NEW-%d", id), Date: time.Now()})
	}
	ml := NewMessageList(15, 80)
	ml.SetMessages(tail)
	for ml.viewStart > firstMessage || (ml.viewStart == firstMessage && ml.lineOffset > 0) {
		ml.ScrollUp()
	}
	before := viewLines(ml)
	require.Contains(t, before[0], "╭")
	require.Contains(t, before[1], "NEW-10")

	ml.PrependMessages([]domain.Message{tallMessage(5, 30)})
	assert.Equal(t, before, viewLines(ml), "prepending keeps the frame on screen")

	ml.ScrollUp()
	assert.Equal(t, firstMessage, ml.viewStart)
	assert.Equal(t, ml.itemHeight(firstMessage)-2, ml.lineOffset)
	after := viewLines(ml)
	assert.Equal(t, before[0], after[2])
	assert.Equal(t, before[1], after[3])
}
