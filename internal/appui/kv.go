package appui

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/workspace"
	"github.com/liwook/WireReq/locales"
)

func kvPanel(list *kvList) ui.Element {
	el := ui.Column().Style(panelFillStyle)
	el.Children(func() {
		ui.Box().Style(kvTableStyle).Children(func() {
			ui.Row().Style(kvHeaderStyle).Children(func() {
				ui.Box().Style(kvDotCellStyle)
				ui.Box().Style(kvCheckCellStyle)
				ui.Box().Style(kvFieldCellStyle).Children(func() {
					ui.Text("Key").Style(kvHeaderTextStyle).Style(s.Width(s.Fill))
				})
				ui.Box().Style(kvFieldCellStyle, s.Grow(1.5)).Children(func() {
					ui.Text("Value").Style(kvHeaderTextStyle).Style(s.Width(s.Fill))
				})
				ui.Box().Style(kvActionCellStyle).Children(func() {
					ui.Button(locales.Msg0181).Label(locales.Msg0182()).Tooltip(locales.Msg0182()).
						OnClick(list.add).Style(kvAddButtonStyle)
				})
			})
			ui.ScrollView().Style(kvScrollStyle).Children(func() {
				ui.For(list.rows, func(row *kvRow) string { return row.id }, func(row *kvRow) {
					kvRowView(list, row)
				})
			})
		})
	})
	return el
}

func kvRowView(list *kvList, row *kvRow) {
	ui.Row().Style(kvRowStyle).Group().
		Style(s.Dynamic(func() s.Attr {
			if row.enabled.Get() {
				return s.Attr{}
			}
			return s.Opacity(0.7)
		})).
		Children(func() {
			ui.Box().Style(kvDotCellStyle).Children(func() {
				ui.Box().Style(kvActiveDotStyle)
			})
			ui.Box().Style(kvCheckCellStyle).Children(func() {
				ui.Checkbox(row.enabled, "").Label(locales.Msg0183()).Tooltip(locales.Msg0184()).
					Style(s.Gap(0), s.Width(18), s.Height(18), s.NoShrink(true))
			})
			ui.Box().Style(kvFieldCellStyle).Children(func() {
				ui.TextInput(row.key).Placeholder("Key").Label("Key").
					Style(kvInputStyle, s.Width(s.Fill))
			})
			ui.Box().Style(kvFieldCellStyle, s.Grow(1.5)).Children(func() {
				ui.TextInput(row.value).Placeholder("Value").Label("Value").
					Style(kvInputStyle, s.Width(s.Fill))
			})
			ui.Box().Style(kvActionCellStyle).Children(func() {
				ui.Button("−").Label(locales.Msg0185()).Tooltip(locales.Msg0185()).
					OnClick(func() { list.remove(row.id) }).Style(kvDeleteButtonStyle)
			})
		})
}

type kvRow struct {
	id      string
	enabled *ui.Signal[bool]
	key     *ui.Signal[string]
	value   *ui.Signal[string]
}

type kvList struct {
	prefix string
	rows   *ui.Signal[[]*kvRow]
	next   int
}

func newKVList(prefix string, values []workspace.KV) *kvList {
	l := &kvList{prefix: prefix}
	rows := make([]*kvRow, 0, len(values))
	for _, value := range values {
		l.next++
		rows = append(rows, &kvRow{
			id:      prefix + "-" + strconv.Itoa(l.next),
			enabled: ui.NewSignal(value.Enabled),
			key:     ui.NewSignal(value.Key),
			value:   ui.NewSignal(value.Value),
		})
	}
	l.rows = ui.NewSignalFunc(rows, nil)
	return l
}

func (l *kvList) add() {
	l.next++
	row := &kvRow{
		id:      l.prefix + "-" + strconv.Itoa(l.next),
		enabled: ui.NewSignal(true),
		key:     ui.NewSignal(""),
		value:   ui.NewSignal(""),
	}
	l.rows.Update(func(rows []*kvRow) []*kvRow {
		return append(rows, row)
	})
}

func (l *kvList) remove(id string) {
	l.rows.Update(func(rows []*kvRow) []*kvRow {
		out := make([]*kvRow, 0, len(rows))
		for _, row := range rows {
			if row.id != id {
				out = append(out, row)
			}
		}
		return out
	})
}

func (l *kvList) toWorkspace() []workspace.KV {
	rows := l.rows.Get()
	out := make([]workspace.KV, 0, len(rows))
	for _, row := range rows {
		out = append(out, workspace.KV{
			Enabled: row.enabled.Get(),
			Key:     row.key.Get(),
			Value:   row.value.Get(),
		})
	}
	return out
}

type multipartPart struct {
	id          string
	enabled     *ui.Signal[bool]
	name        *ui.Signal[string]
	kind        *ui.Signal[string]
	value       *ui.Signal[string]
	filePath    *ui.Signal[string]
	contentType *ui.Signal[string]
}

type multipartList struct {
	prefix string
	parts  *ui.Signal[[]*multipartPart]
	next   int
}

func newMultipartList(prefix string, values []workspace.MultipartPart) *multipartList {
	l := &multipartList{prefix: prefix}
	parts := make([]*multipartPart, 0, len(values))
	for _, value := range values {
		l.next++
		parts = append(parts, &multipartPart{
			id:          prefix + "-" + strconv.Itoa(l.next),
			enabled:     ui.NewSignal(value.Enabled),
			name:        ui.NewSignal(value.Name),
			kind:        ui.NewSignal(normalizeMultipartKind(value.Kind)),
			value:       ui.NewSignal(value.Value),
			filePath:    ui.NewSignal(value.FilePath),
			contentType: ui.NewSignal(value.ContentType),
		})
	}
	l.parts = ui.NewSignalFunc(parts, nil)
	return l
}

func (l *multipartList) add(kind string) {
	l.next++
	part := &multipartPart{
		id:          l.prefix + "-" + strconv.Itoa(l.next),
		enabled:     ui.NewSignal(true),
		name:        ui.NewSignal(""),
		kind:        ui.NewSignal(normalizeMultipartKind(kind)),
		value:       ui.NewSignal(""),
		filePath:    ui.NewSignal(""),
		contentType: ui.NewSignal(""),
	}
	l.parts.Update(func(parts []*multipartPart) []*multipartPart {
		return append(parts, part)
	})
}

func (l *multipartList) remove(id string) {
	l.parts.Update(func(parts []*multipartPart) []*multipartPart {
		out := make([]*multipartPart, 0, len(parts))
		for _, part := range parts {
			if part.id != id {
				out = append(out, part)
			}
		}
		return out
	})
}

func (l *multipartList) toWorkspace() []workspace.MultipartPart {
	parts := l.parts.Get()
	out := make([]workspace.MultipartPart, 0, len(parts))
	for _, part := range parts {
		out = append(out, workspace.MultipartPart{
			Enabled:     part.enabled.Get(),
			Name:        part.name.Get(),
			Kind:        part.kind.Get(),
			Value:       part.value.Get(),
			FilePath:    part.filePath.Get(),
			ContentType: part.contentType.Get(),
		})
	}
	return out
}

func normalizeMultipartKind(kind string) string {
	if kind == multipartFile {
		return multipartFile
	}
	return multipartText
}

func multipartKindName(kind string) string {
	if kind == multipartFile {
		return locales.Msg0210()
	}
	return locales.Msg0205()
}

func localizedBodyMode(value string) string {
	switch value {
	case bodyNone:
		return locales.Msg0208()
	case bodyText:
		return locales.Msg0205()
	case bodyForm:
		return locales.Msg0206()
	case bodyBinary:
		return locales.Msg0207()
	default:
		return value
	}
}

func localizedAuthType(value string) string {
	if value == authNone {
		return locales.Msg0209()
	}
	return value
}

func localizedComposeType(value string) string {
	switch value {
	case composeText:
		return locales.Msg0205()
	case composeBinary:
		return locales.Msg0207()
	default:
		return value
	}
}
