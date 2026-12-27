package main

import (
	"fmt"
	"io"

	"github.com/fatih/color"
)

var bannerRows = []string{
	"███████╗██╗  ██╗██╗  ██╗ ██████╗ ",
	"██╔════╝██║ ██╔╝██║ ██╔╝██╔═══██╗",
	"█████╗  █████╔╝ █████╔╝ ██║   ██║",
	"██╔══╝  ██╔═██╗ ██╔═██╗ ██║   ██║",
	"███████╗██║  ██╗██║  ██╗╚██████╔╝",
	"╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝ ",
}

// Two rows per color: a magenta → blue → cyan fade down the letters.
var bannerColors = []*color.Color{
	color.New(color.FgMagenta, color.Bold),
	color.New(color.FgMagenta, color.Bold),
	color.New(color.FgBlue, color.Bold),
	color.New(color.FgBlue, color.Bold),
	color.New(color.FgCyan, color.Bold),
	color.New(color.FgCyan, color.Bold),
}

var taglineC = color.New(color.FgHiBlack)

// printBanner writes the EKKO logo and tagline. fatih/color drops the colors
// on its own when stdout isn't a terminal or NO_COLOR is set.
func printBanner(w io.Writer) {
	fmt.Fprintln(w)
	for i, row := range bannerRows {
		bannerColors[i].Fprintln(w, "  "+row)
	}
	taglineC.Fprintf(w, "  gitops for the ekko clusters · %s\n\n", version)
}
