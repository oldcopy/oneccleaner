package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"1c-tools-go/internal/onec"
)

func (ui *UI) handleSorting(gtx layout.Context) {
	if ui.SortNameClick.Clicked(gtx) {
		ui.toggleSort(onec.SortByName, true)
	}
	if ui.SortStatusClick.Clicked(gtx) {
		ui.toggleSort(onec.SortByStatus, false)
	}
	if ui.SortSizeClick.Clicked(gtx) {
		ui.toggleSort(onec.SortBySize, false)
	}
}

func (ui *UI) toggleSort(col onec.SortColumn, defaultAsc bool) {
	if ui.CurrentSortCol == col {
		ui.SortAscending = !ui.SortAscending
	} else {
		ui.CurrentSortCol = col
		ui.SortAscending = defaultAsc
	}
	ui.Manager.Sort(ui.CurrentSortCol, ui.SortAscending)
}

func (ui *UI) layoutTableCard(gtx layout.Context) layout.Dimensions {
	// Гарантируем, что срез кликов соответствует количеству баз
	if len(ui.RowClicks) < len(ui.Manager.Bases) {
		diff := len(ui.Manager.Bases) - len(ui.RowClicks)
		ui.RowClicks = append(ui.RowClicks, make([]widget.Clickable, diff)...)
	}

	return drawCard(gtx, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return ui.layoutTableHeader(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return drawDivider(gtx)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return material.List(ui.Theme, &ui.List).Layout(gtx, len(ui.Manager.Bases), func(gtx layout.Context, i int) layout.Dimensions {
					return ui.layoutBaseRow(gtx, i, ui.Manager.Bases[i])
				})
			}),
		)
	})
}

func (ui *UI) layoutTableHeader(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(36)
				lbl := material.Caption(ui.Theme, "Тип")
				lbl.Color = color.NRGBA{R: 110, G: 118, B: 129, A: 255}
				return lbl.Layout(gtx)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				title := "Информационная база" + ui.sortArrow(onec.SortByName)
				return ui.headerButton(gtx, &ui.SortNameClick, onec.SortByName, title)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(96)
				title := "Статус" + ui.sortArrow(onec.SortByStatus)
				return ui.headerButton(gtx, &ui.SortStatusClick, onec.SortByStatus, title)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(90)
				title := "Кэш" + ui.sortArrow(onec.SortBySize)
				return ui.headerButton(gtx, &ui.SortSizeClick, onec.SortBySize, title)
			}),
		)
	})
}

func (ui *UI) sortArrow(col onec.SortColumn) string {
	if ui.CurrentSortCol != col {
		return ""
	}
	if ui.SortAscending {
		return " ▲"
	}
	return " ▼"
}

func (ui *UI) headerButton(gtx layout.Context, click *widget.Clickable, col onec.SortColumn, label string) layout.Dimensions {
	return material.Clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		lbl := material.Body2(ui.Theme, label)
		if ui.CurrentSortCol == col {
			lbl.Color = color.NRGBA{R: 25, G: 118, B: 210, A: 255}
		} else {
			lbl.Color = color.NRGBA{R: 90, G: 98, B: 108, A: 255}
		}
		return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4)}.Layout(gtx, lbl.Layout)
	})
}

func (ui *UI) layoutBaseRow(gtx layout.Context, index int, b *onec.InfoBase) layout.Dimensions {
	snap := ui.Manager.GetBaseSnapshot(b)

	if ui.RowClicks[index].Clicked(gtx) {
		ui.SelectedID = snap.ID
	}

	bgColor := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	if ui.SelectedID != "" && ui.SelectedID == snap.ID {
		bgColor = color.NRGBA{R: 255, G: 217, B: 102, A: 255} // Подсветка выбранной строки (жёлто-оранжевый 1С)
	}

	return material.Clickable(gtx, &ui.RowClicks[index], func(gtx layout.Context) layout.Dimensions {
		return drawRectBg(gtx, bgColor, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Dp(36)
						return ui.renderTypeIcon(gtx, snap)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body1(ui.Theme, snap.Name)
						lbl.MaxLines = 1
						return lbl.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Dp(96)
						return ui.renderStatusIcons(gtx, snap)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Dp(90)
						lbl := material.Body2(ui.Theme, onec.FormatSize(snap.CacheSize))
						lbl.Alignment = text.End
						if snap.CacheSize == 0 {
							lbl.Color = color.NRGBA{R: 160, G: 165, B: 175, A: 255}
						}
						return lbl.Layout(gtx)
					}),
				)
			})
		})
	})
}

func (ui *UI) renderTypeIcon(gtx layout.Context, b onec.InfoBase) layout.Dimensions {
	gtx.Constraints.Min = image.Pt(gtx.Dp(20), gtx.Dp(20))
	gtx.Constraints.Max = gtx.Constraints.Min

	switch b.Type {
	case onec.TypeFile:
		c := color.NRGBA{R: 245, G: 158, B: 11, A: 255}
		if b.IsNetwork {
			c = color.NRGBA{R: 59, G: 130, B: 246, A: 255}
		}
		return ui.Icons.Folder.Layout(gtx, c)
	case onec.TypeServer:
		return ui.Icons.Server.Layout(gtx, color.NRGBA{R: 71, G: 85, B: 105, A: 255})
	case onec.TypeWeb:
		return ui.Icons.Web.Layout(gtx, color.NRGBA{R: 14, G: 165, B: 233, A: 255})
	default:
		return ui.Icons.Error.Layout(gtx, color.NRGBA{R: 220, G: 38, B: 38, A: 255})
	}
}

func (ui *UI) renderStatusIcons(gtx layout.Context, b onec.InfoBase) layout.Dimensions {
	inactiveColor := color.NRGBA{R: 200, G: 205, B: 215, A: 60}
	runColor := inactiveColor
	lckColor := inactiveColor
	errColor := inactiveColor

	if b.StatusRUN {
		runColor = color.NRGBA{R: 22, G: 163, B: 74, A: 255}
	}
	if b.StatusLCK {
		lckColor = color.NRGBA{R: 234, G: 88, B: 12, A: 255}
	}
	if b.StatusERR {
		errColor = color.NRGBA{R: 220, G: 38, B: 38, A: 255}
	}

	drawSlot := func(gtx layout.Context, ic *widget.Icon, col color.NRGBA) layout.Dimensions {
		gtx.Constraints.Min = image.Pt(gtx.Dp(20), gtx.Dp(20))
		gtx.Constraints.Max = gtx.Constraints.Min
		return ic.Layout(gtx, col)
	}

	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawSlot(gtx, ui.Icons.Run, runColor) }),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawSlot(gtx, ui.Icons.Lock, lckColor) }),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawSlot(gtx, ui.Icons.Error, errColor) }),
	)
}
