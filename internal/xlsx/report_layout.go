package xlsx

import (
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

type reportField struct {
	span  int
	value any
	style look
}

func (r *report) band(sheet string, row int, height float64, fields ...reportField) error {
	col := 1
	for _, item := range fields {
		from, to := cell(col, row), cell(col+item.span-1, row)
		if item.span > 1 {
			if err := r.f.MergeCell(sheet, from, to); err != nil {
				return err
			}
		}
		if item.value != nil {
			if err := r.f.SetCellValue(sheet, from, item.value); err != nil {
				return err
			}
		}
		style, err := r.style(item.style)
		if err != nil {
			return err
		}
		if err := r.f.SetCellStyle(sheet, from, to, style); err != nil {
			return err
		}
		col += item.span
	}
	return r.f.SetRowHeight(sheet, row, min(height, excelize.MaxRowHeight))
}

func shortCaption(text string, limit int) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) <= limit {
		return string(runes)
	}
	return strings.TrimSpace(string(runes[:limit-1])) + "…"
}

func textHeight(text string, width int) float64 {
	width = max(width, 8)
	lines := 0
	for line := range strings.SplitSeq(text, "\n") {
		lines++
		used := 0
		for word := range strings.FieldsSeq(line) {
			n := utf8.RuneCountInString(word)
			if used > 0 && used+n+1 > width {
				lines++
				used = 0
			}
			if used > 0 {
				used++
			}
			lines += (n - 1) / width
			used += (n-1)%width + 1
		}
	}
	return float64(9 + 14*min(lines, 28))
}

func (r *report) page(sheet string, wide int) error {
	orientation, a4, tall := "landscape", 9, 0
	if sheet == summarySheet {
		orientation, tall = "portrait", 1
	}
	opt := &excelize.PageLayoutOptions{Size: &a4, Orientation: &orientation, FitToWidth: &wide, FitToHeight: &tall}
	if err := r.f.SetPageLayout(sheet, opt); err != nil {
		return err
	}
	fit, grid := true, false
	tab := workDone
	switch sheet {
	case timelineSheet:
		tab = summaryColor
	case lateSheet, pastDueSheet:
		tab = critDone
	case milestoneSheet:
		tab = amber
	}
	if err := r.f.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit, TabColorRGB: &tab}); err != nil {
		return err
	}
	if err := r.f.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: &grid}); err != nil {
		return err
	}
	side, edge, foot := 0.35, 0.53, 0.23
	if err := r.f.SetPageMargins(sheet, &excelize.PageLayoutMarginsOptions{
		Left: &side, Right: &side, Top: &edge, Bottom: &edge, Footer: &foot, Header: &foot,
	}); err != nil {
		return err
	}
	footer := &excelize.HeaderFooterOptions{
		OddFooter: "&L&9&A&C&9" + r.asOfShort() + "&R&9&P / &N",
	}
	if sheet == timelineSheet {
		footer.OddHeader = "&L&9 " + strings.ReplaceAll(shortCaption(r.title(), 48), "&", "&&")
	}
	return r.f.SetHeaderFooter(sheet, footer)
}

func (r *report) widths(sheet string, widths []float64) error {
	for i, w := range widths {
		col, _ := excelize.ColumnNumberToName(i + 1)
		if err := r.f.SetColWidth(sheet, col, col, w); err != nil {
			return err
		}
	}
	return nil
}
