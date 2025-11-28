package drawer

import "github.com/rthornton128/goncurses"

func messageBorder(msgwin *goncurses.Window) {
	msgwin.Border(goncurses.ACS_VLINE, goncurses.ACS_VLINE, goncurses.ACS_HLINE, goncurses.ACS_HLINE, goncurses.ACS_ULCORNER, goncurses.ACS_URCORNER, goncurses.ACS_LTEE, goncurses.ACS_RTEE)
}

func statsBorder(statswin *goncurses.Window) {
	statswin.Border(goncurses.ACS_VLINE, goncurses.ACS_VLINE, goncurses.ACS_HLINE, goncurses.ACS_HLINE, goncurses.ACS_ULCORNER, goncurses.ACS_URCORNER, goncurses.ACS_LTEE, goncurses.ACS_RTEE)
}

func mapBorder(mapwin *goncurses.Window) {
	mapwin.Border(goncurses.ACS_VLINE, goncurses.ACS_VLINE, goncurses.ACS_HLINE, goncurses.ACS_HLINE, goncurses.ACS_ULCORNER, goncurses.ACS_URCORNER, goncurses.ACS_LTEE, goncurses.ACS_RTEE)
}
