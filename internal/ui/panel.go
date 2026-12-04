package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"1c-tools-go/internal/onec"
)

func (ui *UI) layoutRightPanel(gtx layout.Context) layout.Dimensions {
	selected := ui.findSelectedBase()
	busy := ui.busy()

	var snap onec.InfoBase
	if selected != nil {
		snap = ui.Manager.GetBaseSnapshot(selected)
	}

	// Обработка нажатий кнопок очистки (в горутинах, чтобы не блокировать UI)
	if selected != nil && !snap.StatusRUN && !busy {
		includeProfile := ui.IncludeProfileFiles
		if ui.BtnClearRoaming.Clicked(gtx) {
			ui.runAsync(func() {
				_ = ui.Manager.ClearRoamingCache(selected, includeProfile)
			})
		}
		if ui.BtnClearLocal.Clicked(gtx) {
			ui.runAsync(func() {
				_ = ui.Manager.ClearLocalCache(selected, includeProfile)
			})
		}
		if ui.BtnClearAll.Clicked(gtx) {
			ui.runAsync(func() {
				_ = ui.Manager.ClearAllCache(selected, includeProfile)
			})
		}
		if ui.BtnUnlock.Clicked(gtx) {
			ui.runAsync(func() {
				_ = ui.Manager.UnlockFileBase(selected)
			})
		}
	}

	// Открытие директорий в Проводнике
	if selected != nil {
		if ui.BtnOpenLocalCache.Clicked(gtx) && snap.LocalCachePath != "" {
			openFolder(snap.LocalCachePath)
		}
		if ui.BtnOpenRoamingCache.Clicked(gtx) && snap.RoamingCachePath != "" {
			openFolder(snap.RoamingCachePath)
		}
		if ui.BtnOpenBaseDir.Clicked(gtx) && snap.FilePath != "" {
			openFolder(snap.FilePath)
		}
	}

	// Чекбокс профильных файлов
	if ui.ProfileFilesClick.Clicked(gtx) {
		ui.IncludeProfileFiles = !ui.IncludeProfileFiles
	}

	// Поиск / удаление осиротевшего кэша
	if ui.OrphanedCacheBtn.Clicked(gtx) && !busy {
		ui.handleOrphanedCacheClick()
	}

	return drawCard(gtx, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if selected == nil {
				lbl := material.Body2(ui.Theme, "Выберите базу из списка слева для очистки кэша или разблокировки.")
				lbl.Color = color.NRGBA{R: 120, G: 125, B: 135, A: 255}
				return lbl.Layout(gtx)
			}

			canCleanRoaming := !busy && !snap.StatusRUN && (snap.HasRoaming || snap.HasLocal)
			canCleanLocal := !busy && !snap.StatusRUN && snap.HasLocal
			canCleanAll := !busy && !snap.StatusRUN && (snap.HasRoaming || snap.HasLocal)
			canUnlock := !busy && !snap.StatusRUN && snap.Type == onec.TypeFile && !snap.IsNetwork && snap.StatusLCK

			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return material.Subtitle1(ui.Theme, snap.Name).Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							sub := material.Caption(ui.Theme, snap.ConnectRaw)
							sub.Color = color.NRGBA{R: 110, G: 118, B: 129, A: 255}
							return sub.Layout(gtx)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if snap.Type == onec.TypeFile && snap.FilePath != "" {
								return material.Clickable(gtx, &ui.BtnOpenBaseDir, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Pt(gtx.Dp(14), gtx.Dp(14))
									gtx.Constraints.Max = gtx.Constraints.Min
									return ui.Icons.Folder.Layout(gtx, color.NRGBA{R: 110, G: 118, B: 129, A: 255})
								})
							}
							return layout.Dimensions{}
						}),
					)
				}),

				layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),

				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return actionButton(gtx, ui.Theme, &ui.BtnClearRoaming, "Очистить кэш настроек", canCleanRoaming)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),

				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return actionButton(gtx, ui.Theme, &ui.BtnClearLocal, "Очистить кэш метаданных", canCleanLocal)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),

				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return actionButton(gtx, ui.Theme, &ui.BtnClearAll, "Очистить весь кэш", canCleanAll)
				}),

				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !canUnlock {
						return layout.Dimensions{}
					}
					return layout.Inset{Top: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(ui.Theme, &ui.BtnUnlock, "Снять блокировку (1CL/CDN)")
						btn.Background = color.NRGBA{R: 222, G: 71, B: 52, A: 255}
						return btn.Layout(gtx)
					})
				}),

				layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.layoutProfileCheckbox(gtx)
				}),

				layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.layoutCachePathRow(gtx, "Каталог кеша настроек", &ui.BtnOpenRoamingCache)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.layoutCachePathRow(gtx, "Каталог кеша метаданных", &ui.BtnOpenLocalCache)
				}),

				layout.Rigid(layout.Spacer{Height: unit.Dp(24)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.layoutOrphanedButton(gtx, busy)
				}),
			)
		})
	})
}

func (ui *UI) runAsync(fn func()) {
	ui.setBusy(true)
	go func() {
		defer ui.setBusy(false)
		fn()
	}()
}

func (ui *UI) handleOrphanedCacheClick() {
	ui.mu.Lock()
	existing := ui.OrphanedCaches
	ui.mu.Unlock()

	ui.runAsync(func() {
		if len(existing) > 0 {
			_ = ui.Manager.DeleteOrphanedCaches(existing)
			// Перепроверяем остаток на случай, если часть файлов была занята
			rem, _ := ui.Manager.FindOrphanedCaches()
			var remSize int64
			for _, c := range rem {
				remSize += c.Size
			}
			ui.mu.Lock()
			ui.OrphanedCaches = rem
			ui.OrphanedSize = remSize
			ui.OrphanedChecked = true
			ui.mu.Unlock()
			return
		}

		caches, err := ui.Manager.FindOrphanedCaches()
		if err == nil {
			var total int64
			for _, c := range caches {
				total += c.Size
			}
			ui.mu.Lock()
			ui.OrphanedCaches = caches
			ui.OrphanedSize = total
			ui.OrphanedChecked = true
			ui.mu.Unlock()
		}
	})
}

func (ui *UI) layoutOrphanedButton(gtx layout.Context, busy bool) layout.Dimensions {
	ui.mu.Lock()
	hasOrphaned := len(ui.OrphanedCaches) > 0
	orphanedSize := ui.OrphanedSize
	checked := ui.OrphanedChecked
	ui.mu.Unlock()

	if hasOrphaned {
		label := "Удалить осиротевший кэш (" + onec.FormatSize(orphanedSize) + ")"
		return actionButton(gtx, ui.Theme, &ui.OrphanedCacheBtn, label, !busy)
	}
	if checked {
		return actionButton(gtx, ui.Theme, &ui.OrphanedCacheBtn, "Осиротевший кэш не найден", !busy)
	}
	return actionButton(gtx, ui.Theme, &ui.OrphanedCacheBtn, "Найти осиротевший кэш", !busy)
}

func (ui *UI) layoutProfileCheckbox(gtx layout.Context) layout.Dimensions {
	return material.Clickable(gtx, &ui.ProfileFilesClick, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				size := gtx.Dp(16)
				gtx.Constraints.Min = image.Pt(size, size)
				gtx.Constraints.Max = gtx.Constraints.Min

				defer clip.Rect(image.Rect(0, 0, size, size)).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{R: 230, G: 155, B: 25, A: 255})

				if !ui.IncludeProfileFiles {
					border := gtx.Dp(1)
					defer clip.Rect(image.Rect(border, border, size-border, size-border)).Push(gtx.Ops).Pop()
					paint.Fill(gtx.Ops, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
				}
				return layout.Dimensions{Size: image.Pt(size, size)}
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.Body2(ui.Theme, "Удалять общие настройки").Layout(gtx)
			}),
		)
	})
}

func (ui *UI) layoutCachePathRow(gtx layout.Context, label string, click *widget.Clickable) layout.Dimensions {
	return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.Clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body2(ui.Theme, label)
					lbl.Color = color.NRGBA{R: 110, G: 118, B: 129, A: 255}
					return lbl.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Pt(gtx.Dp(14), gtx.Dp(14))
					gtx.Constraints.Max = gtx.Constraints.Min
					return ui.Icons.Folder.Layout(gtx, color.NRGBA{R: 110, G: 118, B: 129, A: 255})
				}),
			)
		})
	})
}
