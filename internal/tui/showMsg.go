package tui

import "charm.land/huh/v2"

func ShowMessage(title, message string) error {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewNote().
				Title(title).
				Description(message),
		),
	).Run()
}
