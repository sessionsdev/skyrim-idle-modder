package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"time"

	"skyrim-idle-modder/internal/core"
	"skyrim-idle-modder/internal/economy"
	"skyrim-idle-modder/internal/events"
	"skyrim-idle-modder/internal/game"
	"skyrim-idle-modder/internal/save"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	screenWidth  = 1280
	screenHeight = 720
)

// Theme colors
var (
	colorBackground     = color.RGBA{30, 30, 35, 255}
	colorPanel          = color.RGBA{40, 40, 48, 255}
	colorPanelHighlight = color.RGBA{50, 50, 60, 255}
	colorGold           = color.RGBA{218, 165, 32, 255}
	colorGoldDark       = color.RGBA{178, 135, 20, 255}
	colorGreen          = color.RGBA{76, 175, 80, 255}
	colorRed            = color.RGBA{244, 67, 54, 255}
	colorYellow         = color.RGBA{255, 193, 7, 255}
	colorTextPrimary    = color.RGBA{240, 240, 240, 255}
	colorTextSecondary  = color.RGBA{180, 180, 180, 255}
	colorPrestige       = color.RGBA{156, 39, 176, 255}
)

// IdleGame is the main game struct implementing ebiten.Game
type IdleGame struct {
	// Core game state
	state       *game.State
	player      *core.PlayerState
	calculator  *economy.Calculator
	ticker      *game.Ticker
	saveManager *save.Manager
	dispatcher  *events.Dispatcher

	// UI
	ui        *ebitenui.UI
	fontFace  text.Face
	fontBold  text.Face
	fontLarge text.Face

	// UI widget references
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

	// Screen panels
	mainPanel     *widget.Container
	upgradesPanel *widget.Container

	// State tracking
	offlineResult   *economy.OfflineResult
	showingOffline  bool
	currentScreen   game.Screen
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Skyrim Idle Modder")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	game, err := NewIdleGame()
	if err != nil {
		log.Fatal(err)
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

// NewIdleGame creates a new game instance
func NewIdleGame() (*IdleGame, error) {
	rand.Seed(time.Now().UnixNano())

	// Create save manager
	saveManager, err := save.NewManager()
	if err != nil {
		return nil, err
	}

	// Load or create player state
	var player *core.PlayerState
	if saveManager.Exists() {
		player, err = saveManager.Load()
		if err != nil {
			player = core.NewPlayerState()
		}
	} else {
		player = core.NewPlayerState()
	}

	// Create game components
	dispatcher := events.NewDispatcher()
	calculator := economy.NewCalculator()
	ticker := game.NewTicker(calculator, dispatcher)
	state := game.NewState()
	state.SetPhase(game.PhasePlaying)

	g := &IdleGame{
		state:        state,
		player:       player,
		calculator:   calculator,
		ticker:       ticker,
		saveManager:  saveManager,
		dispatcher:   dispatcher,
		currentScreen: game.ScreenMain,
	}

	// Calculate offline progress
	if saveManager.Exists() {
		offlineResult := economy.CalculateOfflineProgress(player)
		if offlineResult.ModPointsEarned > 0 {
			g.offlineResult = &offlineResult
			economy.ApplyOfflineProgress(player, offlineResult)
			g.showingOffline = true
		}
	}

	// Load fonts
	g.loadFonts()

	// Build UI
	g.buildUI()

	return g, nil
}

func (g *IdleGame) loadFonts() {
	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
	}
	g.fontFace = &text.GoTextFace{
		Source: fontSource,
		Size:   14,
	}
	g.fontLarge = &text.GoTextFace{
		Source: fontSource,
		Size:   24,
	}

	boldSource, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		log.Fatal(err)
	}
	g.fontBold = &text.GoTextFace{
		Source: boldSource,
		Size:   16,
	}
}

func (g *IdleGame) buildUI() {
	rootContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
			widget.GridLayoutOpts.Padding(widget.Insets{}),
			widget.GridLayoutOpts.Spacing(0, 0),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorBackground)),
	)

	// Header
	header := g.buildHeader()
	rootContainer.AddChild(header)

	// Main content
	mainContent := g.buildMainContent()
	rootContainer.AddChild(mainContent)

	// Footer
	footer := g.buildFooter()
	rootContainer.AddChild(footer)

	g.ui = &ebitenui.UI{Container: rootContainer}
}

func (g *IdleGame) buildHeader() widget.PreferredSizeLocateableWidget {
	header := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(10)),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorPanel)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(0, 60),
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{
				HorizontalPosition: widget.GridLayoutPositionStart,
				VerticalPosition:   widget.GridLayoutPositionStart,
			}),
		),
	)

	// Title on left
	title := widget.NewText(
		widget.TextOpts.Text("SKYRIM IDLE MODDER", g.fontBold, colorGold),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)
	header.AddChild(title)

	// Hours info on right
	hoursContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(2),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionEnd,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
	)

	g.hoursModdingLabel = widget.NewText(
		widget.TextOpts.Text("Hours Modding: 0.0", g.fontFace, colorTextSecondary),
	)
	g.hoursPlayingLabel = widget.NewText(
		widget.TextOpts.Text("Hours Playing: 0.0", g.fontFace, colorTextSecondary),
	)
	hoursContainer.AddChild(g.hoursModdingLabel)
	hoursContainer.AddChild(g.hoursPlayingLabel)
	header.AddChild(hoursContainer)

	return header
}

func (g *IdleGame) buildMainContent() widget.PreferredSizeLocateableWidget {
	mainContent := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}),
			widget.GridLayoutOpts.Spacing(10, 0),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(10)),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorBackground)),
	)

	// Left sidebar - mod list
	leftPanel := g.buildModListPanel()
	mainContent.AddChild(leftPanel)

	// Right side - stacked panels (only one visible at a time)
	rightContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewStackedLayout()),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorBackground)),
	)

	// Main game panel
	g.mainPanel = g.buildMainPanel()
	rightContainer.AddChild(g.mainPanel)

	// Upgrades panel
	g.upgradesPanel = g.buildUpgradesPanel()
	g.upgradesPanel.GetWidget().Visibility = widget.Visibility_Hide
	rightContainer.AddChild(g.upgradesPanel)

	mainContent.AddChild(rightContainer)

	return mainContent
}

func (g *IdleGame) buildModListPanel() widget.PreferredSizeLocateableWidget {
	panel := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)),
			widget.RowLayoutOpts.Spacing(10),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorPanel)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(280, 0),
		),
	)

	// Header
	modListHeader := widget.NewText(
		widget.TextOpts.Text("MOD LIST", g.fontBold, colorTextPrimary),
	)
	panel.AddChild(modListHeader)

	// Mod list container
	g.modListContainer = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(2),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
			widget.WidgetOpts.MinSize(260, 300),
		),
	)

	scrollContainer := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(g.modListContainer),
		widget.ScrollContainerOpts.StretchContentWidth(),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: image.NewNineSliceColor(colorPanelHighlight),
			Mask: image.NewNineSliceColor(colorPanelHighlight),
		}),
		widget.ScrollContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
			widget.WidgetOpts.MinSize(260, 300),
		),
	)
	panel.AddChild(scrollContainer)

	// Stability
	stabilityContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(5),
		)),
	)
	stabilityLabel := widget.NewText(
		widget.TextOpts.Text("Stability:", g.fontFace, colorTextSecondary),
	)
	g.stabilityLabel = widget.NewText(
		widget.TextOpts.Text("100%", g.fontBold, colorGreen),
	)
	stabilityContainer.AddChild(stabilityLabel)
	stabilityContainer.AddChild(g.stabilityLabel)
	panel.AddChild(stabilityContainer)

	return panel
}

func (g *IdleGame) buildMainPanel() *widget.Container {
	panel := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)),
			widget.RowLayoutOpts.Spacing(15),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorPanel)),
	)

	// Event banner (starts hidden)
	g.eventBanner = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorYellow)),
	)
	g.eventText = widget.NewText(
		widget.TextOpts.Text("", g.fontFace, colorBackground),
	)
	g.eventBanner.AddChild(g.eventText)
	// Start hidden
	g.eventBanner.GetWidget().Visibility = widget.Visibility_Hide
	panel.AddChild(g.eventBanner)

	// Install button
	installButton := g.createButton("INSTALL MOD", colorGold, colorGoldDark, func() {
		g.handleClick()
	})
	panel.AddChild(installButton)

	// Click value
	g.clickValueLabel = widget.NewText(
		widget.TextOpts.Text("(+1 MP)", g.fontFace, colorTextSecondary),
	)
	panel.AddChild(g.clickValueLabel)

	// Mod points display
	g.modPointsLabel = widget.NewText(
		widget.TextOpts.Text("Mod Points: 0", g.fontLarge, colorGold),
	)
	panel.AddChild(g.modPointsLabel)

	g.perSecondLabel = widget.NewText(
		widget.TextOpts.Text("Per Second: 0", g.fontFace, colorTextSecondary),
	)
	panel.AddChild(g.perSecondLabel)

	g.tierLabel = widget.NewText(
		widget.TextOpts.Text("Tier: Manual Installation", g.fontFace, colorTextPrimary),
	)
	panel.AddChild(g.tierLabel)

	return panel
}

func (g *IdleGame) buildUpgradesPanel() *widget.Container {
	panel := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)),
			widget.RowLayoutOpts.Spacing(10),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorPanel)),
	)

	// Header
	header := widget.NewText(
		widget.TextOpts.Text("UPGRADES", g.fontBold, colorGold),
	)
	panel.AddChild(header)

	// Create scrollable upgrade list
	upgradeListContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(8),
		)),
	)

	// Add upgrade buttons for available upgrades
	upgradeIDs := []core.UpgradeID{
		core.UpgradeBetterMouse,
		core.UpgradeDoubleClick,
		core.UpgradeMechanicalKeyboard,
		core.UpgradeNexusPremium,
		core.UpgradeVortexIntegration,
		core.UpgradeMO2Setup,
		core.UpgradeCrashFixes,
		core.UpgradeLOOTAutosort,
		core.UpgradeBugFixes,
		core.UpgradeSKSEBasic,
		core.UpgradeSkyUI,
		core.UpgradeENBSeries,
		core.UpgradeTexture4K,
	}

	for _, id := range upgradeIDs {
		upgradeID := id // capture for closure
		upgrade, _ := core.GetUpgrade(upgradeID)

		upgradeBtn := g.createUpgradeButton(upgrade, func() {
			g.buyUpgrade(upgradeID)
		})
		upgradeListContainer.AddChild(upgradeBtn)
	}

	scrollContainer := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(upgradeListContainer),
		widget.ScrollContainerOpts.StretchContentWidth(),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: image.NewNineSliceColor(colorPanelHighlight),
			Mask: image.NewNineSliceColor(colorPanelHighlight),
		}),
		widget.ScrollContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
			widget.WidgetOpts.MinSize(400, 400),
		),
	)
	panel.AddChild(scrollContainer)

	return panel
}

func (g *IdleGame) createUpgradeButton(upgrade core.Upgrade, onClick func()) *widget.Button {
	level := g.player.GetUpgradeLevel(upgrade.ID)
	cost := economy.CalculateUpgradeCost(upgrade, level)

	levelStr := fmt.Sprintf("Lv.%d", level)
	if upgrade.MaxLevel > 0 {
		levelStr = fmt.Sprintf("Lv.%d/%d", level, upgrade.MaxLevel)
	}

	text := fmt.Sprintf("%s [%s] - %s MP", upgrade.Name, levelStr, economy.FormatNumber(cost))

	buttonImage := &widget.ButtonImage{
		Idle:    image.NewNineSliceColor(colorPanelHighlight),
		Hover:   image.NewNineSliceColor(colorGoldDark),
		Pressed: image.NewNineSliceColor(colorGold),
	}

	return widget.NewButton(
		widget.ButtonOpts.Image(buttonImage),
		widget.ButtonOpts.Text(text, g.fontFace, &widget.ButtonTextColor{
			Idle:    colorTextPrimary,
			Hover:   colorTextPrimary,
			Pressed: colorBackground,
		}),
		widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(10)),
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			onClick()
		}),
	)
}

func (g *IdleGame) buyUpgrade(upgradeID core.UpgradeID) {
	if g.calculator.BuyUpgrade(g.player, upgradeID) {
		// Rebuild upgrades panel to update prices/levels
		// For simplicity, we just log success - a full implementation would refresh the UI
	}
}

func (g *IdleGame) switchScreen(screen game.Screen) {
	g.currentScreen = screen

	// Hide all panels first
	g.mainPanel.GetWidget().Visibility = widget.Visibility_Hide
	g.upgradesPanel.GetWidget().Visibility = widget.Visibility_Hide

	// Show the selected panel
	switch screen {
	case game.ScreenMain:
		g.mainPanel.GetWidget().Visibility = widget.Visibility_Show
	case game.ScreenUpgrades:
		g.upgradesPanel.GetWidget().Visibility = widget.Visibility_Show
	case game.ScreenPrestige:
		// For now, just show main - prestige screen not implemented yet
		g.mainPanel.GetWidget().Visibility = widget.Visibility_Show
	default:
		g.mainPanel.GetWidget().Visibility = widget.Visibility_Show
	}
}

func (g *IdleGame) buildFooter() widget.PreferredSizeLocateableWidget {
	footer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)),
			widget.RowLayoutOpts.Spacing(10),
		)),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(colorPanel)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(0, 50),
		),
	)

	upgradesBtn := g.createButton("Upgrades", colorPanel, colorPanelHighlight, func() {
		g.switchScreen(game.ScreenUpgrades)
	})
	prestigeBtn := g.createButton("Prestige", colorPrestige, colorPanelHighlight, func() {
		g.switchScreen(game.ScreenPrestige)
	})
	mainBtn := g.createButton("Main", colorGold, colorGoldDark, func() {
		g.switchScreen(game.ScreenMain)
	})

	footer.AddChild(mainBtn)
	footer.AddChild(upgradesBtn)
	footer.AddChild(prestigeBtn)

	return footer
}

func (g *IdleGame) createButton(text string, bgColor, hoverColor color.Color, onClick func()) *widget.Button {
	buttonImage := &widget.ButtonImage{
		Idle:    image.NewNineSliceColor(bgColor),
		Hover:   image.NewNineSliceColor(hoverColor),
		Pressed: image.NewNineSliceColor(hoverColor),
	}

	return widget.NewButton(
		widget.ButtonOpts.Image(buttonImage),
		widget.ButtonOpts.Text(text, g.fontBold, &widget.ButtonTextColor{
			Idle:    colorTextPrimary,
			Hover:   colorTextPrimary,
			Pressed: colorTextPrimary,
		}),
		widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(15)),
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			onClick()
		}),
	)
}

func (g *IdleGame) handleClick() {
	earned := g.calculator.ProcessClick(g.player)

	// Generate mod
	modName := core.GetRandomModName()
	isConflict := rand.Float32() < 0.1

	g.player.AddMod(modName, isConflict)

	// Add to UI list
	g.addModToList(modName, isConflict)

	// Emit events
	g.dispatcher.Emit(events.EventModInstalled, events.ModInstalledEventData{
		ModName:         modName,
		ModPointsEarned: earned,
		IsConflict:      isConflict,
	})
}

func (g *IdleGame) addModToList(name string, isConflict bool) {
	textColor := colorTextSecondary
	if isConflict {
		textColor = colorRed
	}

	// Truncate long names
	displayName := name
	if len(displayName) > 35 {
		displayName = displayName[:32] + "..."
	}

	modText := widget.NewText(
		widget.TextOpts.Text("• "+displayName, g.fontFace, textColor),
	)

	children := g.modListContainer.Children()
	if len(children) >= 15 {
		g.modListContainer.RemoveChild(children[0])
	}

	g.modListContainer.AddChild(modText)
}

func (g *IdleGame) updateLabels() {
	g.modPointsLabel.Label = fmt.Sprintf("Mod Points: %s", economy.FormatNumber(g.player.ModPoints))

	idleRate := g.calculator.GetIdleRate(g.player)
	g.perSecondLabel.Label = fmt.Sprintf("Per Second: %s", economy.FormatNumber(idleRate))

	clickValue := g.calculator.GetClickValue(g.player)
	g.clickValueLabel.Label = fmt.Sprintf("(+%s MP)", economy.FormatNumber(clickValue))

	g.stabilityLabel.Label = fmt.Sprintf("%.0f%%", g.player.Stability)
	if g.player.Stability >= 75 {
		g.stabilityLabel.Color = colorGreen
	} else if g.player.Stability >= 50 {
		g.stabilityLabel.Color = colorYellow
	} else {
		g.stabilityLabel.Color = colorRed
	}

	tierInfo := core.GetTierInfo(g.player.CurrentTier)
	g.tierLabel.Label = fmt.Sprintf("Tier: %s", tierInfo.Name)

	g.hoursModdingLabel.Label = fmt.Sprintf("Hours Modding: %.1f", g.player.HoursModding)
	g.hoursPlayingLabel.Label = fmt.Sprintf("Hours Playing: %.1f", g.player.HoursPlaying)

	// Update event banner
	if event := g.ticker.GetActiveEvent(); event != nil {
		var bgColor color.Color
		if event.IsBuff {
			bgColor = colorGreen
		} else {
			bgColor = colorRed
		}
		g.eventBanner.BackgroundImage = image.NewNineSliceColor(bgColor)
		remaining := g.ticker.GetEventRemainingTime()
		g.eventText.Label = fmt.Sprintf("%s (%.0fs)", event.Name, remaining.Seconds())
		g.eventBanner.GetWidget().Visibility = widget.Visibility_Show
	} else {
		g.eventBanner.GetWidget().Visibility = widget.Visibility_Hide
	}
}

// Update implements ebiten.Game
func (g *IdleGame) Update() error {
	g.ui.Update()

	// Game tick
	g.ticker.Tick(g.player)

	// Update UI labels
	g.updateLabels()

	// Auto-save
	if g.saveManager.ShouldAutoSave() {
		g.player.LastPlayTime = time.Now()
		_ = g.saveManager.Save(g.player)
	}

	return nil
}

// Draw implements ebiten.Game
func (g *IdleGame) Draw(screen *ebiten.Image) {
	g.ui.Draw(screen)
}

// Layout implements ebiten.Game
func (g *IdleGame) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
