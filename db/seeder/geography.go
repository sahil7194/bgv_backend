package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type seedState struct {
	Name      string
	Districts []seedDistrict
}

type seedDistrict struct {
	Name    string
	Talukas []string
}

var (
	countriesTable = table{name: "countries", key: "name"}
	statesTable    = table{name: "states", key: "name", parent: "country_id"}
	districtsTable = table{name: "districts", key: "name", parent: "state_id"}
	talukasTable   = table{name: "talukas", key: "name", parent: "district_id"}
)

// seedGeography seeds every country, then India's states, districts and talukas
// (indiaStates, generated from LGD data in india_data.go).
func seedGeography(ctx context.Context, tx pgx.Tx) error {
	countryIDs, err := upsert(ctx, tx, countriesTable, 0, names(countries))
	if err != nil {
		return err
	}
	indiaID, ok := countryIDs["India"]
	if !ok {
		return fmt.Errorf("countries: India was not seeded")
	}

	stateNames := make([]string, len(indiaStates))
	for i, s := range indiaStates {
		stateNames[i] = s.Name
	}
	stateIDs, err := upsert(ctx, tx, statesTable, indiaID, names(stateNames))
	if err != nil {
		return err
	}

	for _, s := range indiaStates {
		districtNames := make([]string, len(s.Districts))
		for i, d := range s.Districts {
			districtNames[i] = d.Name
		}
		districtIDs, err := upsert(ctx, tx, districtsTable, stateIDs[s.Name], names(districtNames))
		if err != nil {
			return fmt.Errorf("%s: %w", s.Name, err)
		}

		for _, d := range s.Districts {
			if len(d.Talukas) == 0 {
				continue
			}
			if _, err := upsert(ctx, tx, talukasTable, districtIDs[d.Name], names(d.Talukas)); err != nil {
				return fmt.Errorf("%s / %s: %w", s.Name, d.Name, err)
			}
		}
	}
	return nil
}

// countries: UN member and observer states, plus a few territories that commonly
// appear on education and employment records.
var countries = []string{
	"India",
	"Afghanistan", "Albania", "Algeria", "Andorra", "Angola", "Antigua and Barbuda", "Argentina",
	"Armenia", "Australia", "Austria", "Azerbaijan", "Bahamas", "Bahrain", "Bangladesh", "Barbados",
	"Belarus", "Belgium", "Belize", "Benin", "Bhutan", "Bolivia", "Bosnia and Herzegovina", "Botswana",
	"Brazil", "Brunei", "Bulgaria", "Burkina Faso", "Burundi", "Cabo Verde", "Cambodia", "Cameroon",
	"Canada", "Central African Republic", "Chad", "Chile", "China", "Colombia", "Comoros", "Congo",
	"Costa Rica", "Cote d'Ivoire", "Croatia", "Cuba", "Cyprus", "Czechia",
	"Democratic Republic of the Congo", "Denmark", "Djibouti", "Dominica", "Dominican Republic",
	"Ecuador", "Egypt", "El Salvador", "Equatorial Guinea", "Eritrea", "Estonia", "Eswatini",
	"Ethiopia", "Fiji", "Finland", "France", "Gabon", "Gambia", "Georgia", "Germany", "Ghana",
	"Greece", "Grenada", "Guatemala", "Guinea", "Guinea-Bissau", "Guyana", "Haiti", "Holy See",
	"Honduras", "Hong Kong", "Hungary", "Iceland", "Indonesia", "Iran", "Iraq", "Ireland", "Israel",
	"Italy", "Jamaica", "Japan", "Jordan", "Kazakhstan", "Kenya", "Kiribati", "Kuwait", "Kyrgyzstan",
	"Laos", "Latvia", "Lebanon", "Lesotho", "Liberia", "Libya", "Liechtenstein", "Lithuania",
	"Luxembourg", "Macau", "Madagascar", "Malawi", "Malaysia", "Maldives", "Mali", "Malta",
	"Marshall Islands", "Mauritania", "Mauritius", "Mexico", "Micronesia", "Moldova", "Monaco",
	"Mongolia", "Montenegro", "Morocco", "Mozambique", "Myanmar", "Namibia", "Nauru", "Nepal",
	"Netherlands", "New Zealand", "Nicaragua", "Niger", "Nigeria", "North Korea", "North Macedonia",
	"Norway", "Oman", "Pakistan", "Palau", "Palestine", "Panama", "Papua New Guinea", "Paraguay",
	"Peru", "Philippines", "Poland", "Portugal", "Puerto Rico", "Qatar", "Romania", "Russia",
	"Rwanda", "Saint Kitts and Nevis", "Saint Lucia", "Saint Vincent and the Grenadines", "Samoa",
	"San Marino", "Sao Tome and Principe", "Saudi Arabia", "Senegal", "Serbia", "Seychelles",
	"Sierra Leone", "Singapore", "Slovakia", "Slovenia", "Solomon Islands", "Somalia",
	"South Africa", "South Korea", "South Sudan", "Spain", "Sri Lanka", "Sudan", "Suriname",
	"Sweden", "Switzerland", "Syria", "Taiwan", "Tajikistan", "Tanzania", "Thailand", "Timor-Leste",
	"Togo", "Tonga", "Trinidad and Tobago", "Tunisia", "Turkey", "Turkmenistan", "Tuvalu", "Uganda",
	"Ukraine", "United Arab Emirates", "United Kingdom", "United States", "Uruguay", "Uzbekistan",
	"Vanuatu", "Venezuela", "Vietnam", "Yemen", "Zambia", "Zimbabwe",
}
