package helpers

func GetFontStyle(styleNumber int) string {

	if styleNumber == 1 {
		// Bold Green with Shadow
		return "subtitles=%s:force_style='Alignment=10,FontSize=20,PrimaryColour=&H00FF00&,Bold=1,Shadow=1'"

	} else if styleNumber == 2 {
		// Bold Cyan with Shadow
		return "subtitles=%s:force_style='Alignment=10,FontSize=20,PrimaryColour=&H00FFFF00&,Bold=1,Shadow=1'"
	} else if styleNumber == 3 {
		// Bold Purple with Shadow
		return "subtitles=%s:force_style='Alignment=10,FontSize=20,PrimaryColour=&H00FF00FF&,Bold=1,Shadow=1'"
	} else {
		// Return default option 1
		return "subtitles=%s:force_style='Alignment=10,FontSize=20,PrimaryColour=&H00FF00&,Bold=1,Shadow=1'"
	}

}
