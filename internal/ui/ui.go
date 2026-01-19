package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"skyrim-idle-modder/internal/core"
	"skyrim-idle-modder/internal/economy"
	"skyrim-idle-modder/internal/events"
	"skyrim-idle-modder/internal/game"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// UI manages the game's user interface
type UI struct {
	eui          *ebitenui.UI
	gameState    *game.State
	player       *core.PlayerState
	calculator   *economy.Calculator

	// Fonts
	fontFace     text.Face
	fontFaceBold text.Face
	fontFaceLarge text.Face

	// Widget references for updates
	modPointsLabel    *widget.Text
	perSecondLabel    *widget.Text
	clickValueLabel   *widget.Text
	stabilityLabel    *widget.Text
	tierLabel         *widget.Text
	hoursModdingLabel *widget.Text
	hoursPlayingLabel *widget.Text
	modListContainer  *widget.Container
	eventBanner       *widget.Container
	eventText         *widget.Text

	// Callbacks
	onClickInstall   func()
	onBuyUpgrade     func(core.UpgradeID)
	onPrestige       func()

	// Notification queue
	notifications    []string
}

// NewUI creates a new UI manager
func NewUI(gameState *game.State, player *core.PlayerState, calc *economy.Calculator) *UI {
	ui := &UI{
		gameState:  gameState,
		player:     player,
		calculator: calc,
	}

	ui.loadFonts()
	ui.buildUI()

	return ui
}

func (u *UI) loadFonts() {
	// Load regular font
	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
	}
	u.fontFace = &text.GoTextFace{
		Source: fontSource,
		Size:   14,
	}
	u.fontFaceLarge = &text.GoTextFace{
		Source: fontSource,
		Size:   20,
	}

	// Load bold font
	boldSource, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		log.Fatal(err)
	}
	u.fontFaceBold = &text.GoTextFace{
		Source: boldSource,
		Size:   16,
	}
}

func (u *UI) buildUI() {
	// Root container
	rootContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(0)),
			widget.GridLayoutOpts.Spacing(0, 0),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(ColorBackground)),
	)

	// Header
	header := u.buildHeader()
	rootContainer.AddChild(header)

	// Main content area
	mainContent := u.buildMainContent()
	rootContainer.AddChild(mainContent)

	// Footer with tabs
	footer := u.buildFooter()
	rootContainer.AddChild(footer)

	u.eui = &ebitenui.UI{Container: rootContainer}
}

func (u *UI) buildHeader() *widget.Container {
	header := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)),
			widget.RowLayoutOpts.Spacing(20),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(ColorPanel)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(0, 60),
		),
	)

	// Title
	title := widget.NewText(
		widget.TextOpts.Text("SKYRIM IDLE MODDER", u.fontFaceBold, ColorGold),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
		),
	)
	header.AddChild(title)

	// Hours info on right side
	hoursContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(2),
		)),
	)

	u.hoursModdingLabel = widget.NewText(
		widget.TextOpts.Text("Hours Modding: 0.0", u.fontFace, ColorTextSecondary),
	)
	u.hoursPlayingLabel = widget.NewText(
		widget.TextOpts.Text("Hours Playing: 0.0", u.fontFace, ColorTextSecondary),
	)

	hoursContainer.AddChild(u.hoursModdingLabel)
	hoursContainer.AddChild(u.hoursPlayingLabel)
	header.AddChild(hoursContainer)

	return header
}

func (u *UI) buildMainContent() *widget.Container {
	mainContent := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}),
			widget.GridLayoutOpts.Spacing(10, 0),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(10)),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(ColorBackground)),
	)

	// Left sidebar - mod list
	leftPanel := u.buildModListPanel()
	mainContent.AddChild(leftPanel)

	// Right panel - main game area
	rightPanel := u.buildMainPanel()
	mainContent.AddChild(rightPanel)

	return mainContent
}

func (u *UI) buildModListPanel() *widget.Container {
	panel := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)),
			widget.RowLayoutOpts.Spacing(10),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(ColorPanel)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(250, 0),
		),
	)

	// Mod list header
	modListHeader := widget.NewText(
		widget.TextOpts.Text("MOD LIST", u.fontFaceBold, ColorTextPrimary),
	)
	panel.AddChild(modListHeader)

	// Scrollable mod list
	u.modListContainer = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(2),
		)),
	)

	scrollContainer := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(u.modListContainer),
		widget.ScrollContainerOpts.StretchContentWidth(),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: image.NewNineSliceColor(ColorPanelHighlight),
		}),
	)
	panel.AddChild(scrollContainer)

	// Stability indicator
	stabilityContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(5),
		)),
	)
	stabilityLabel := widget.NewText(
		widget.TextOpts.Text("Stability:", u.fontFace, ColorTextSecondary),
	)
	u.stabilityLabel = widget.NewText(
		widget.TextOpts.Text("100%", u.fontFaceBold, ColorStability),
	)
	stabilityContainer.AddChild(stabilityLabel)
	stabilityContainer.AddChild(u.stabilityLabel)
	panel.AddChild(stabilityContainer)

	return panel
}

func (u *UI) buildMainPanel() *widget.Container {
	panel := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)),
			widget.RowLayoutOpts.Spacing(15),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(ColorPanel)),
	)

	// Event banner (hidden by default)
	u.eventBanner = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(ColorYellow)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.Visibility(widget.Visibility_Hide),
		),
	)
	u.eventText = widget.NewText(
		widget.TextOpts.Text("", u.fontFace, ColorBackground),
	)
	u.eventBanner.AddChild(u.eventText)
	panel.AddChild(u.eventBanner)

	// Install button
	installButton := u.createButton("INSTALL MOD", ColorGold, ColorGoldDark, func() {
		if u.onClickInstall != nil {
			u.onClickInstall()
		}
	})
	panel.AddChild(installButton)

	// Click value label
	u.clickValueLabel = widget.NewText(
		widget.TextOpts.Text("(+1 MP)", u.fontFace, ColorTextSecondary),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
	)
	panel.AddChild(u.clickValueLabel)

	// Mod points display
	mpContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(5),
		)),
	)

	u.modPointsLabel = widget.NewText(
		widget.TextOpts.Text("Mod Points: 0", u.fontFaceLarge, ColorGold),
	)
	u.perSecondLabel = widget.NewText(
		widget.TextOpts.Text("Per Second: 0", u.fontFace, ColorTextSecondary),
	)
	u.tierLabel = widget.NewText(
		widget.TextOpts.Text("Tier: Manual Installation", u.fontFace, ColorTextPrimary),
	)

	mpContainer.AddChild(u.modPointsLabel)
	mpContainer.AddChild(u.perSecondLabel)
	mpContainer.AddChild(u.tierLabel)
	panel.AddChild(mpContainer)

	return panel
}

func (u *UI) buildFooter() *widget.Container {
	footer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(5)),
			widget.RowLayoutOpts.Spacing(10),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(ColorPanel)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(0, 50),
		),
	)

	// Tab buttons
	upgradesBtn := u.createButton("Upgrades", ColorPanel, ColorPanelHighlight, func() {
		u.gameState.SetScreen(game.ScreenUpgrades)
	})
	prestigeBtn := u.createButton("Prestige", ColorPrestige, ColorPanelHighlight, func() {
		u.gameState.SetScreen(game.ScreenPrestige)
	})
	achievementsBtn := u.createButton("Achievements", ColorPanel, ColorPanelHighlight, func() {
		u.gameState.SetScreen(game.ScreenAchievements)
	})
	settingsBtn := u.createButton("Settings", ColorPanel, ColorPanelHighlight, func() {
		u.gameState.SetScreen(game.ScreenSettings)
	})

	footer.AddChild(upgradesBtn)
	footer.AddChild(prestigeBtn)
	footer.AddChild(achievementsBtn)
	footer.AddChild(settingsBtn)

	return footer
}

func (u *UI) createButton(text string, bgColor, hoverColor color.Color, onClick func()) *widget.Button {
	buttonImage := &widget.ButtonImage{
		Idle:    image.NewNineSliceColor(bgColor),
		Hover:   image.NewNineSliceColor(hoverColor),
		Pressed: image.NewNineSliceColor(hoverColor),
	}

	button := widget.NewButton(
		widget.ButtonOpts.Image(buttonImage),
		widget.ButtonOpts.Text(text, u.fontFaceBold, &widget.ButtonTextColor{
			Idle:    ColorTextPrimary,
			Hover:   ColorTextPrimary,
			Pressed: ColorTextPrimary,
		}),
		widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(15)),
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			if onClick != nil {
				onClick()
			}
		}),
	)

	return button
}

// SetOnClickInstall sets the callback for the install button
func (u *UI) SetOnClickInstall(callback func()) {
	u.onClickInstall = callback
}

// SetOnBuyUpgrade sets the callback for buying upgrades
func (u *UI) SetOnBuyUpgrade(callback func(core.UpgradeID)) {
	u.onBuyUpgrade = callback
}

// SetOnPrestige sets the callback for prestiging
func (u *UI) SetOnPrestige(callback func()) {
	u.onPrestige = callback
}

// Update updates the UI state
func (u *UI) Update() {
	u.eui.Update()
	u.updateLabels()
}

func (u *UI) updateLabels() {
	// Update mod points
	u.modPointsLabel.Label = fmt.Sprintf("Mod Points: %s", economy.FormatNumber(u.player.ModPoints))

	// Update per second
	idleRate := u.calculator.GetIdleRate(u.player)
	u.perSecondLabel.Label = fmt.Sprintf("Per Second: %s", economy.FormatNumber(idleRate))

	// Update click value
	clickValue := u.calculator.GetClickValue(u.player)
	u.clickValueLabel.Label = fmt.Sprintf("(+%s MP)", economy.FormatNumber(clickValue))

	// Update stability
	u.stabilityLabel.Label = fmt.Sprintf("%.0f%%", u.player.Stability)
	u.stabilityLabel.Color = GetStabilityColor(u.player.Stability)

	// Update tier
	tierInfo := core.GetTierInfo(u.player.CurrentTier)
	u.tierLabel.Label = fmt.Sprintf("Tier: %s", tierInfo.Name)

	// Update hours
	u.hoursModdingLabel.Label = fmt.Sprintf("Hours Modding: %.1f", u.player.HoursModding)
	u.hoursPlayingLabel.Label = fmt.Sprintf("Hours Playing: %.1f", u.player.HoursPlaying)
}

// AddModToList adds a mod to the visual mod list
func (u *UI) AddModToList(name string, isConflict bool) {
	textColor := ColorTextSecondary
	if isConflict {
		textColor = ColorRed
	}

	modText := widget.NewText(
		widget.TextOpts.Text("• "+name, u.fontFace, textColor),
	)

	// Remove oldest if too many
	children := u.modListContainer.Children()
	if len(children) >= 20 {
		u.modListContainer.RemoveChild(children[0])
	}

	u.modListContainer.AddChild(modText)
}

// ShowEvent displays an event banner
func (u *UI) ShowEvent(event *events.RandomEventDefinition) {
	if event == nil {
		u.eventBanner.GetWidget().Visibility = widget.Visibility_Hide
		return
	}

	var bgColor color.Color
	if event.IsBuff {
		bgColor = ColorGreen
	} else {
		bgColor = ColorRed
	}
	u.eventBanner.BackgroundImage = image.NewNineSliceColor(bgColor)
	u.eventText.Label = fmt.Sprintf("%s - %s", event.Name, event.Description)
	u.eventBanner.GetWidget().Visibility = widget.Visibility_Show
}

// HideEvent hides the event banner
func (u *UI) HideEvent() {
	u.eventBanner.GetWidget().Visibility = widget.Visibility_Hide
}

// ShowNotification adds a notification to show
func (u *UI) ShowNotification(message string) {
	u.notifications = append(u.notifications, message)
}

// Draw draws the UI
func (u *UI) Draw(screen *ebiten.Image) {
	u.eui.Draw(screen)
}
