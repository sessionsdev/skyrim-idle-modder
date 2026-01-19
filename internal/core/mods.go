package core

import (
	"math/rand"
)

// FunnyModNames contains all the hilarious mod names
var FunnyModNames = []string{
	// Classic meme mods
	"Thomas the Tank Engine Dragons Deluxe HD 4K",
	"Macho Man Randy Savage Dragon Replacer",
	"Shrek Replacer for Giants",
	"Posh Mudcrabs With Monocles",
	"Exploding Chickens of Doom",
	"Swearing Mudcrabs Uncensored Edition",
	"Nicolas Cage Moon",
	"Crimes Against Nature",
	"Really Useful Dragons",
	"My Little Pony Dragon Conversion",

	// Immersive everything
	"Immersive Immersion Immersifier",
	"Truly Immersive Horse Balls",
	"Immersive Sweetroll Eating Animations",
	"Immersive Guard Dialogue Overhaul Overhaul",
	"Immersive Bucket Placement",
	"Immersive Septim Clinking Sounds",
	"Immersive Carrots",
	"Immersive Wood Chopping Extended",
	"Immersive Cow Tipping Simulator",
	"Immersive Standing Around",

	// Texture packs
	"Better Sweetrolls 8K Textures",
	"4K Cheese Wheels Ultra Detailed",
	"Hyper Realistic Cabbages 16K",
	"HD Mudcrab Retexture Deluxe",
	"Ultra High Poly Forks and Spoons",
	"Photorealistic Mead Bottles",
	"8K Horse Teeth",
	"Better Brooms in 4K",
	"Realistic Water Bucket Reflections",
	"Every Stone in Skyrim 4K Overhaul",

	// SkyUI variants
	"SkyUI But It Actually Works This Time",
	"SkyUI for People Who Hate SkyUI",
	"SkyUI Except Everything Is Comic Sans",
	"SkyUI With Even More Nested Menus",
	"SkyUI Papyrus Crash Fix Fix Fix",

	// Follower mods
	"Inigo But He Comments On Every Mod You Install",
	"Sofia but She's Socially Appropriate",
	"Serana Dialogue Add-On Add-On",
	"Yet Another Lydia Replacement",
	"A Follower Who Doesn't Block Doorways",
	"Companion With Working Brain AI",
	"Follower That Actually Stays Put",

	// Bug fixes
	"Unofficial Skyrim Unofficial Patch Unofficial Fix",
	"Bugfix for the Bugfix",
	"Patch for Patch Incompatibility Patch",
	"Fix for That One Quest That Never Works",
	"CTD Prevention CTD Fix",
	"Stability Mod That Causes Instability",

	// Gameplay overhauls
	"Realistic Horse Physics Extreme Edition",
	"Better Combat That Breaks Everything",
	"Difficulty Mod for Masochists",
	"Survival Mode But Even More Annoying",
	"Frostfall But You Die If You Look At Snow",
	"Needs Based Living Ultimate Supreme",
	"Sleep Is Actually Required Now",

	// Visual enhancements
	"ENB Preset That Will Melt Your GPU",
	"Graphics Mod That Requires NASA Computer",
	"Lighting Overhaul That Breaks Every Interior",
	"Weather Mod Incompatible With Everything",
	"Grass Mod That Spawns 50 Million Blades",
	"Tree Overhaul That Covers Every Road",

	// Sound and audio
	"Better Lydia Nagging Sounds",
	"Dramatic Combat Music for Walking",
	"ASMR Dragon Shouts",
	"Lo-Fi Hip Hop Radio For Dragonsreach",
	"Bethesda Launcher Alert Sounds Removed",

	// Armor and weapons
	"Skimpy Armor for Historical Accuracy",
	"100 New Swords That All Look The Same",
	"Anime Weapons Lore Friendly Version",
	"Actually Good Looking Imperial Armor",
	"Cloaks That Clip Through Everything",

	// Magic
	"Spell Package Ultimate Contains 3 Spells",
	"Apocalypse Spell Overhaul for Apocalypse",
	"Magic That Actually Scales Properly",
	"Destruction Magic Is Useful Now",
	"Conjuration Summons Better Than You",

	// Cities and locations
	"JK's Whiterun Performance Edition Still Lags",
	"Open Cities but Prepare for Crashes",
	"Every City Has 500 More NPCs Now",
	"Hold Border Guards That Are Hostile",

	// Quality of Life
	"Quick Loot But It Steals Accidentally",
	"Better Map Markers All 10000 Of Them",
	"Fast Travel From Anywhere Even Combat",
	"Auto Harvest But Also Auto Steal",
	"Skip Intro Better Way",
	"Alternate Start That Takes Longer Than Original",

	// Weird and specific
	"Better Jumping Animations 4.7.2 Hotfix",
	"Argonian Toenail Improvement Mod",
	"Nazeem Goes To The Cloud District Finally",
	"Heimskr Volume Reduction -90dB Edition",
	"Remove Children Annoying Dialogue",
	"Dogs Look Like Dogs Now",
	"Chickens Report Crimes Disabled",
	"Guards Forget Your Crimes After 5 Seconds",
	"M'aiq Lies Corrected",
	"Belethor Personality Improvement",
}

// ModPrefixes can be combined with suffixes
var ModPrefixes = []string{
	"Better", "Enhanced", "Improved", "Ultimate", "Realistic",
	"Immersive", "HD", "4K", "8K", "True", "Actual",
	"Fixed", "Patched", "Overhauled", "Revamped", "Redone",
	"Expanded", "Extended", "Complete", "Total", "Mega",
}

// ModSuffixes can be combined with prefixes
var ModSuffixes = []string{
	"Overhaul", "Replacer", "Retexture", "Expansion", "Redux",
	"Remastered", "Enhanced Edition", "Deluxe", "Plus", "Pro",
	"Ultimate Edition", "Complete Collection", "All-In-One",
	"Special Edition", "Legendary Edition", "GOTY Edition",
	"Performance Version", "Lite Version", "Full Version",
}

// ModSubjects are things that can be modded
var ModSubjects = []string{
	"Dragons", "Guards", "Bandits", "Sweetrolls", "Mudcrabs",
	"Horses", "Trees", "Grass", "Water", "Weather",
	"Smithing", "Alchemy", "Combat", "Magic", "Stealth",
	"Whiterun", "Solitude", "Windhelm", "Riften", "Markarth",
	"Lydia", "Serana", "Nazeem", "Belethor", "Heimskr",
	"Arrows", "Swords", "Bows", "Shields", "Helmets",
	"Cheese", "Potions", "Books", "Gems", "Lockpicks",
}

// GetRandomModName returns a random funny mod name
func GetRandomModName() string {
	// 70% chance to use predefined funny name
	if rand.Float32() < 0.7 {
		return FunnyModNames[rand.Intn(len(FunnyModNames))]
	}

	// 30% chance to generate a procedural name
	prefix := ModPrefixes[rand.Intn(len(ModPrefixes))]
	subject := ModSubjects[rand.Intn(len(ModSubjects))]
	suffix := ModSuffixes[rand.Intn(len(ModSuffixes))]

	return prefix + " " + subject + " " + suffix
}

// ConflictingModPairs contains pairs of mods that "conflict"
var ConflictingModPairs = [][]string{
	{"Open Cities", "JK's Skyrim"},
	{"Immersive Citizens", "AI Overhaul"},
	{"Realistic Needs", "iNeed"},
	{"Ordinator", "Vokrii"},
	{"Climates of Tamriel", "Vivid Weathers"},
	{"SkyUI", "Any UI Mod"},
	{"USSEP", "Literally Everything"},
	{"Your Load Order", "Stability"},
	{"60 FPS", "ENB"},
	{"More NPCs", "Your RAM"},
}

// GetRandomConflict returns a random mod conflict message
func GetRandomConflict() string {
	pair := ConflictingModPairs[rand.Intn(len(ConflictingModPairs))]
	return pair[0] + " conflicts with " + pair[1]
}
