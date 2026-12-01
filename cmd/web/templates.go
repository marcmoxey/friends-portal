package main

type card struct {
	Title, Description, App, URL, Icon, Status string
}

type templateData struct {
	Cards            []card
	WatchURL         string
	MinecraftAddress string
}
