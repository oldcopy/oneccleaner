package ui

import (
	"image/color"
	"sync"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"1c-tools-go/internal/onec"
)

type AppIcons struct {
	Folder *widget.Icon // File
	Server *widget.Icon // SRV
	Web    *widget.Icon // WS
	Run    *widget.Icon // RUN
	Lock   *widget.Icon // LCK
	Error  *widget.Icon // ERR
}

func mustIcon(data []byte) *widget.Icon {
	ic, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return ic
}

type UI struct {
	Theme      *material.Theme
	Manager    *onec.Manager
	Icons      AppIcons
	invalidate func()

	// Состояние списка и выбора
	List       widget.List
	RowClicks  []widget.Clickable
	SelectedID string

	// Кнопки сортировки в шапке таблицы
	SortNameClick   widget.Clickable
	SortStatusClick widget.Clickable
	SortSizeClick   widget.Clickable
	CurrentSortCol  onec.SortColumn
	SortAscending   bool

	// Кнопки действий (правая панель)
	BtnClearRoaming widget.Clickable // Очистить кэш настроек
	BtnClearLocal   widget.Clickable // Очистить кэш метаданных
	BtnClearAll     widget.Clickable // Очистить весь кэш
	BtnUnlock       widget.Clickable // Разблокировать базу (1CL/CDN)

	// Чекбокс: удалять общие настройки (профильные файлы)
	IncludeProfileFiles bool
	ProfileFilesClick   widget.Clickable

	// Кнопки открытия папок кэша и базы
	BtnOpenLocalCache   widget.Clickable
	BtnOpenRoamingCache widget.Clickable
	BtnOpenBaseDir      widget.Clickable

	// Осиротевший кэш и фоновые операции
	OrphanedCacheBtn widget.Clickable
	mu               sync.Mutex
	isBusy           bool
	OrphanedCaches   []onec.OrphanedCache
	OrphanedSize     int64
	OrphanedChecked  bool
}

func New(mgr *onec.Manager) *UI {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	th.Palette.Bg = color.NRGBA{R: 240, G: 240, B: 240, A: 255} // Фон в стиле 1С (светло-серый)

	ui := &UI{
		Theme:          th,
		Manager:        mgr,
		CurrentSortCol: onec.SortByName,
		SortAscending:  true,
		RowClicks:      make([]widget.Clickable, len(mgr.Bases)),
		Icons: AppIcons{
			Folder: mustIcon(icons.FileFolder),
			Server: mustIcon(icons.DeviceStorage),
			Web:    mustIcon(icons.ActionLanguage),
			Run:    mustIcon(icons.AVPlayCircleFilled),
			Lock:   mustIcon(icons.ActionLock),
			Error:  mustIcon(icons.AlertError),
		},
	}
	ui.List.Axis = layout.Vertical
	mgr.Sort(ui.CurrentSortCol, ui.SortAscending)
	if len(mgr.Bases) > 0 {
		ui.SelectedID = mgr.Bases[0].ID
	}
	return ui
}

// SetInvalidate сохраняет функцию перерисовки окна для фоновых задач UI
func (ui *UI) SetInvalidate(fn func()) {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	ui.invalidate = fn
}

func (ui *UI) requestRedraw() {
	ui.mu.Lock()
	fn := ui.invalidate
	ui.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (ui *UI) setBusy(v bool) {
	ui.mu.Lock()
	ui.isBusy = v
	ui.mu.Unlock()
	ui.requestRedraw()
}

func (ui *UI) busy() bool {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	return ui.isBusy
}

// findSelectedBase находит выбранную базу по её GUID
func (ui *UI) findSelectedBase() *onec.InfoBase {
	if ui.SelectedID == "" {
		return nil
	}
	for _, b := range ui.Manager.Bases {
		if b.ID == ui.SelectedID {
			return b
		}
	}
	return nil
}

func (ui *UI) Layout(gtx layout.Context) layout.Dimensions {
	ui.handleSorting(gtx)

	// Заливка общего фона окна
	paint.Fill(gtx.Ops, ui.Theme.Palette.Bg)

	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			// Левая часть: Таблица баз
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return ui.layoutTableCard(gtx)
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
			// Правая часть: Панель действий (ширина 240dp)
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(240)
				gtx.Constraints.Max.X = gtx.Dp(240)
				return ui.layoutRightPanel(gtx)
			}),
		)
	})
}
