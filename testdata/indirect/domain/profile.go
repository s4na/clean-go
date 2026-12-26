package domain

import "example.com/indirect/shared"

type Profile struct {
	Name     string
	Nickname shared.OptionalText
}

func (p Profile) DisplayName() string {
	if p.Nickname.Valid && p.Nickname.String != "" {
		return p.Nickname.String
	}
	return p.Name
}
