package components

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every kind of rich block, nested and with long tokens, in a group and a
// private chat, at widths of either parity: what is measured for a message is
// what is rendered for it, and from 40 columns on no row leaves the pane. A
// channel reference and the unsupported placeholder are wrapped like any
// other row: left unwrapped, a long channel name ran past the border.
func TestRichItemHeight_MatchesRenderAndStaysWithinWidth(t *testing.T) {
	now := time.Now()
	longToken := strings.Repeat("verylongunbreakableidentifier/", 4) + "end"
	linked := domain.RichText{
		Kind: domain.RichTextConcat,
		Children: []domain.RichText{
			para("см. "),
			{Kind: domain.RichTextURL, URL: "https://example.com/very/long/url/with/query?foo=bar&baz=qux", Children: []domain.RichText{
				{Kind: domain.RichTextBold, Children: []domain.RichText{para("длинная ссылка на документацию ⚙️ и ещё слова")}},
			}},
			para(" и "),
			{Kind: domain.RichTextFixed, Children: []domain.RichText{para("inline_code_with_underscores_and_⚙️_icon")}},
			para("\nвторой абзац с эмодзи ✅ и пробелами   "),
		},
	}
	msgs := []domain.Message{
		{ID: 1, Date: now, Text: "anchor"},
		{
			ID: 2, Date: now, ReplyToMsgID: 1, Forward: &domain.ForwardInfo{From: "Anton"},
			SenderName: "Very Long Bot Display Name Here",
			Reactions:  []domain.Reaction{{Emoji: "👍", Count: 5}, {Emoji: "⚙️", Count: 1}},
			Rich: richMessageWith(
				domain.RichBlock{Kind: domain.RichAuthorDate, Author: para("Автор Статьи"), Date: now.Unix()},
				domain.RichBlock{Kind: domain.RichAuthorDate, Date: now.Unix()},
				domain.RichBlock{Kind: domain.RichHeading, Level: 1, Text: para("Заголовок первого уровня ⚙️")},
				domain.RichBlock{Kind: domain.RichSubtitle, Text: linked},
				domain.RichBlock{Kind: domain.RichParagraph, Text: linked},
				domain.RichBlock{Kind: domain.RichPreformatted, Text: para("func main() {\n\tif ok {\n\t\tfmt.Println(\"" + longToken + "\")\n\t}\n}")},
				domain.RichBlock{Kind: domain.RichBlockquote, Caption: para("Источник"), Blocks: []domain.RichBlock{
					{Kind: domain.RichParagraph, Text: linked},
					{Kind: domain.RichBlockquote, Text: para("вложенная цитата: " + longToken)},
				}},
				domain.RichBlock{Kind: domain.RichPullquote, Text: para("Большая вынесенная цитата для проверки переноса"), Caption: para("Автор")},
				domain.RichBlock{Kind: domain.RichList, Items: []domain.RichItem{
					{Blocks: []domain.RichBlock{
						{Kind: domain.RichParagraph, Text: linked},
						{Kind: domain.RichDetails, Title: para("Вложенные детали"), Blocks: []domain.RichBlock{
							{Kind: domain.RichPreformatted, Text: para("line1\n\tindented_line_longer_than_usual_buffer_width")},
						}},
					}},
				}},
				domain.RichBlock{Kind: domain.RichDetails, Title: para("Длинный заголовок спойлера который может переноситься"), Blocks: []domain.RichBlock{
					{Kind: domain.RichParagraph, Text: para(strings.Repeat("слово ", 40))},
				}},
				domain.RichBlock{Kind: domain.RichTable, Bordered: true, Rows: [][]domain.RichCell{
					{{Text: para("Col1"), Header: true}, {Text: para("Col2"), Header: true}, {Text: para("Col3"), Header: true}},
					{{Text: para("⚙️ one two three four")}, {Text: para(longToken)}, {Text: linked}},
				}},
				domain.RichBlock{Kind: domain.RichRelatedArticles, Title: para("Связанные"), Articles: []domain.RichArticle{
					{Title: "Очень длинный заголовок связанной статьи", URL: "https://example.com/article/1"},
				}},
				domain.RichBlock{Kind: domain.RichPhoto, Caption: linked},
				domain.RichBlock{Kind: domain.RichCollage, Caption: para("альбом"), Blocks: []domain.RichBlock{
					{Kind: domain.RichPhoto}, {Kind: domain.RichVideo},
				}},
				domain.RichBlock{Kind: domain.RichChannel, ChannelTitle: strings.Repeat("Anton Channel ", 6)},
				domain.RichBlock{Kind: domain.RichMath, Text: para("x^2 + y^2 = z^2")},
				domain.RichBlock{Kind: domain.RichDivider},
				domain.RichBlock{Kind: domain.RichFooter, Text: para("Подвал сообщения")},
				domain.RichBlock{Kind: domain.RichUnsupported},
			),
		},
		{ID: 3, Date: now, IsOut: true, Rich: richMessageWith(
			domain.RichBlock{Kind: domain.RichParagraph, Text: para(strings.Repeat("строка ", 60))},
		)},
	}

	for _, group := range []bool{false, true} {
		for w := 24; w <= 160; w += 7 {
			ml := NewMessageList(30, w)
			ml.isGroup = group
			ml.SetShowIndicator(true)
			ml.SetMessages(msgs)
			for i := range ml.items {
				if ml.items[i].msg.ID == 0 {
					continue // the date separator
				}
				est := ml.itemHeight(i)
				lines := ml.renderItem(i, true)
				require.Equal(t, est, len(lines), "group=%v w=%d item %d: measured and rendered heights", group, w, i)
				for li, line := range lines {
					assert.NotContains(t, line, "\n", "group=%v w=%d item %d line %d", group, w, i, li)
					// Below 40 a table column can be narrower than an emoji
					// sequence, which is #235's measure; from there on no row
					// leaves the pane.
					if w >= 40 {
						assert.LessOrEqual(t, lipgloss.Width(line), w, "group=%v w=%d item %d line %d leaves the pane", group, w, i, li)
					}
				}
			}
		}
	}
}

// A long channel reference and the unsupported-content placeholder wrap to the
// width they are given, as a paragraph does.
func TestRichBlockLines_ChannelAndUnsupportedWrap(t *testing.T) {
	rows := richBlockLines(&domain.RichBlock{Kind: domain.RichChannel, ChannelTitle: strings.Repeat("Anton Channel ", 6)}, 20, 0, false)
	require.Greater(t, len(rows), 1)
	for _, row := range rows {
		assert.LessOrEqual(t, xansi.StringWidth(row), 20)
	}
	rows = richBlockLines(&domain.RichBlock{Kind: domain.RichUnsupported}, 8, 0, false)
	require.Greater(t, len(rows), 1)
	for _, row := range rows {
		assert.LessOrEqual(t, xansi.StringWidth(row), 8)
	}
}
