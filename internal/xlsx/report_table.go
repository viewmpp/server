package xlsx

import (
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
)

type reportTable struct {
	report *report
	name   string
	widths []float64
	header int
}

func (r *report) table(name string, columns []string, widths []float64) (*reportTable, error) {
	if _, err := r.f.NewSheet(name); err != nil {
		return nil, err
	}
	if err := r.widths(name, widths); err != nil {
		return nil, err
	}
	t := &reportTable{report: r, name: name, widths: widths, header: 1}
	if name != pastDueSheet {
		t.header++
		title := r.title()
		if err := r.band(name, 1, max(36, textHeight(title, 60)*1.2),
			reportField{3, title, look{font: gapColor, fill: pine, bold: true, size: 14, wrap: true, indent: 1}},
			reportField{len(columns) - 3, r.asOfShort(), look{fill: pine, font: mint, indent: 1, bold: true}}); err != nil {
			return nil, err
		}
	}
	head, err := r.style(look{bold: true, fill: headFill, font: pine, size: 10, indent: 1})
	if err != nil {
		return nil, err
	}
	if err := r.f.SetSheetRow(name, cell(1, t.header), &columns); err != nil {
		return nil, err
	}
	if err := r.f.SetCellStyle(name, cell(1, t.header), cell(len(columns), t.header), head); err != nil {
		return nil, err
	}
	if err := r.f.SetRowHeight(name, t.header, 26); err != nil {
		return nil, err
	}
	if err := r.f.SetDefinedName(&excelize.DefinedName{
		Name: "_xlnm.Print_Titles", RefersTo: fmt.Sprintf("'%s'!$1:$%d", name, t.header), Scope: name,
	}); err != nil {
		return nil, err
	}
	err = r.f.SetPanes(name, &excelize.Panes{Freeze: true, YSplit: t.header, TopLeftCell: cell(1, t.header+1), ActivePane: "bottomLeft"})
	return t, err
}

func (t *reportTable) empty(text string) error {
	if err := t.report.page(t.name, 1); err != nil {
		return err
	}
	return t.report.band(t.name, t.header+1, 32,
		reportField{len(t.widths), text, look{font: mutedInk, indent: 1, fill: pale}})
}

func (t *reportTable) put(i int, values []any, styles map[int]look) error {
	row := t.header + 1 + i
	f := t.report.f
	if err := f.SetSheetRow(t.name, cell(1, row), &values); err != nil {
		return err
	}
	height := 24.0
	for j, v := range values {
		col := j + 1
		l := styles[col]
		l.rule = true
		if i%2 != 0 && l.fill == "" {
			l.fill = pale
		}
		l.centered = true
		if _, ok := v.(time.Time); ok {
			l.date = true
		}
		if text, ok := v.(string); ok && (col == 2 || col == 3 || col == 9) {
			l.centered = false
			l.indent = 1
			l.wrap = true
			height = max(height, textHeight(text, int(t.widths[j])-6))
		}
		id, err := t.report.style(l)
		if err != nil {
			return err
		}
		axis := cell(col, row)
		if err := f.SetCellStyle(t.name, axis, axis, id); err != nil {
			return err
		}
	}
	return f.SetRowHeight(t.name, row, height)
}

func (t *reportTable) filter(n int) error {
	if err := t.report.f.AutoFilter(t.name, cell(1, t.header)+":"+cell(len(t.widths), t.header+n), nil); err != nil {
		return err
	}
	return t.report.page(t.name, 1)
}
