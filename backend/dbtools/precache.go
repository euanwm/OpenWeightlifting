package dbtools

import (
	"backend/enum"
	"backend/structs"
)

// PreCacheQuery - Queries to pre-cache on startup. It's lazy, but combats the worst offending filter options by pre-caching them.
// I mean, you could literally pre-cache the whole fucking thing but as we all know from the previous sentence...I'm lazy.
func PreCacheQuery() (permutation []structs.LeaderboardPayload) {
	sortBy := []string{"total", "sinclair"}
	federation := []string{"allfeds", "UK", "US", "NVF", "AUS", "FFH", "IWF", "IRE", "OTHER", "CH", "SWE", "DEN", "ISL", "KOR", "FIN", "HUN", "EST", "AUT", "TUR", "UZB", "SRB", "EWF"}
	weightClass := []string{"MALL", "FALL", "MFALL"}
	yearDates := [][2]string{
		{enum.ZeroDate, enum.MaxDate},
		{enum.CurrentYearFilter(), enum.NextYearFitler()},
	}
	// create all permutations and add them to the list
	for _, s := range sortBy {
		for _, f := range federation {
			for _, w := range weightClass {
				for _, y := range yearDates {
					permutation = append(permutation, structs.LeaderboardPayload{
						SortBy:      s,
						Federation:  f,
						WeightClass: w,
						Year:        "",
						StartDate:   y[0],
						EndDate:     y[1],
						Start:       0,
						Stop:        50,
					})
				}
			}
		}
	}
	return
}
