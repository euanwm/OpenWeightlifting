package dbtools

import (
	"backend/enum"
	"backend/structs"
	"reflect"
	"testing"
)

func BenchmarkBuildDatabase(b *testing.B) {
	for i := 0; b.Loop(); i++ {
		dbBuild := structs.LeaderboardData{}
		var eventsData structs.EventsData
		var roster structs.LifterRoster
		BuildDatabase(&dbBuild, &eventsData, &roster)
	}
}

func TestBuildDatabase(t *testing.T) {
	t.Run("BuildDatabase", func(t *testing.T) {
		dbBuild := structs.LeaderboardData{}
		var eventsData structs.EventsData
		var roster structs.LifterRoster
		BuildDatabase(&dbBuild, &eventsData, &roster)
		if len(dbBuild.AllTotals) == 0 {
			t.Errorf("BuildDatabase() = %v, want greater than 0", len(dbBuild.AllTotals))
		}
	})
}

func TestCollateAll(t *testing.T) {
	tests := []struct {
		name         string
		wantAllLifts structs.AllLifts
	}{
		{name: "CollateAll", wantAllLifts: structs.AllLifts{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var eventsData structs.EventsData
			var roster structs.LifterRoster
			if gotAllLifts := CollateAll(&eventsData, &roster); !reflect.DeepEqual(reflect.TypeOf(gotAllLifts), reflect.TypeOf(tt.wantAllLifts)) {
				t.Errorf("CollateAll() = %v, want %v", reflect.TypeOf(gotAllLifts), reflect.TypeOf(tt.wantAllLifts))
			}
		})
	}
}

func TestFilter(t *testing.T) {
	type args struct {
		bigData     []*structs.Lift
		filterQuery structs.LeaderboardPayload
		weightCat   string
	}
	tests := []struct {
		name             string
		args             args
		wantFilteredData structs.LeaderboardResponse
	}{
		{
			name: "FilterByFederation",
			args: args{
				bigData: []*structs.Lift{
					{Event: &structs.Event{Date: "2023-06-01", Federation: "UK"}, Lifter: &structs.Lifter{Name: "John Smith", Gender: enum.Male}, Total: structs.NewFixedFloat(100), Bodyweight: structs.NewFixedFloat(109.00)},
					{Event: &structs.Event{Date: "2023-06-01", Federation: "UK"}, Lifter: &structs.Lifter{Name: "Dave Smith", Gender: enum.Male}, Total: structs.NewFixedFloat(200), Bodyweight: structs.NewFixedFloat(109.00)},
					{Event: &structs.Event{Date: "2023-06-01", Federation: "UK"}, Lifter: &structs.Lifter{Name: "Ethan Smith", Gender: enum.Male}, Total: structs.NewFixedFloat(300), Bodyweight: structs.NewFixedFloat(109.00)},
				},
				filterQuery: structs.LeaderboardPayload{
					Start:       0,
					Stop:        10,
					SortBy:      enum.Total,
					Federation:  enum.ALLFEDS,
					WeightClass: "MALL",
					Year:        "69",
					StartDate:   "2023-01-01",
					EndDate:     "2024-01-01",
				},
				weightCat: "MALL",
			},
			wantFilteredData: structs.LeaderboardResponse{
				Size: 3,
				Data: []*structs.Lift{
					{Event: &structs.Event{Date: "2023-06-01", Federation: "UK"}, Lifter: &structs.Lifter{Name: "John Smith", Gender: enum.Male}, Total: structs.NewFixedFloat(100), Bodyweight: structs.NewFixedFloat(109.00)},
					{Event: &structs.Event{Date: "2023-06-01", Federation: "UK"}, Lifter: &structs.Lifter{Name: "Dave Smith", Gender: enum.Male}, Total: structs.NewFixedFloat(200), Bodyweight: structs.NewFixedFloat(109.00)},
					{Event: &structs.Event{Date: "2023-06-01", Federation: "UK"}, Lifter: &structs.Lifter{Name: "Ethan Smith", Gender: enum.Male}, Total: structs.NewFixedFloat(300), Bodyweight: structs.NewFixedFloat(109.00)},
				},
			},
		},
	}
	var cache QueryCache
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotFilteredData := FilterLifts(tt.args.bigData, tt.args.filterQuery, WeightClassList[tt.args.weightCat], &cache); !reflect.DeepEqual(gotFilteredData, tt.wantFilteredData) {
				t.Errorf("FilterLifts() = %v, want %v", gotFilteredData, tt.wantFilteredData)
			}
		})
	}
}

func TestSortDate(t *testing.T) {
	type args struct {
		sliceStructs []*structs.Lift
		wantedSlice  []*structs.Lift
	}
	tests := []struct {
		name string
		args args
	}{
		{name: "NormalSort", args: args{
			sliceStructs: []*structs.Lift{{Event: &structs.Event{Date: "2020-04-16"}}, {Event: &structs.Event{Date: "2021-03-18"}}, {Event: &structs.Event{Date: "2019-08-24"}}},
			wantedSlice:  []*structs.Lift{{Event: &structs.Event{Date: "2019-08-24"}}, {Event: &structs.Event{Date: "2020-04-16"}}, {Event: &structs.Event{Date: "2021-03-18"}}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SortDate(tt.args.sliceStructs)
			if !reflect.DeepEqual(tt.args.sliceStructs, tt.args.wantedSlice) {
				t.Errorf("SortDate() = %v, want %v", tt.args.sliceStructs, tt.args.wantedSlice)
			}
		})
	}
}

func TestSortLiftsBy(t *testing.T) {
	type args struct {
		bigData []*structs.Lift
		sortBy  string
	}
	tests := []struct {
		name          string
		args          args
		wantFinalData []*structs.Lift
	}{
		{name: "SortBySinclair", args: args{bigData: []*structs.Lift{{Sinclair: structs.NewFixedFloat(300)}, {Sinclair: structs.NewFixedFloat(100)}, {Sinclair: structs.NewFixedFloat(200)}}, sortBy: enum.Sinclair}, wantFinalData: []*structs.Lift{{Sinclair: structs.NewFixedFloat(300)}, {Sinclair: structs.NewFixedFloat(200)}, {Sinclair: structs.NewFixedFloat(100)}}},
		{name: "SortByTotal", args: args{bigData: []*structs.Lift{{Total: structs.NewFixedFloat(300)}, {Total: structs.NewFixedFloat(100)}, {Total: structs.NewFixedFloat(200)}}, sortBy: enum.Total}, wantFinalData: []*structs.Lift{{Total: structs.NewFixedFloat(300)}, {Total: structs.NewFixedFloat(200)}, {Total: structs.NewFixedFloat(100)}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotFinalData := SortLiftsBy(tt.args.bigData, tt.args.sortBy); !reflect.DeepEqual(gotFinalData, tt.wantFinalData) {
				t.Errorf("SortLiftsBy() = %v, want %v", gotFinalData, tt.wantFinalData)
			}
		})
	}
}

func TestSortSinclair(t *testing.T) {
	type args struct {
		sliceStructs []*structs.Lift
		wantedSlice  []*structs.Lift
	}
	tests := []struct {
		name string
		args args
	}{
		{name: "NormalSort", args: args{sliceStructs: []*structs.Lift{{Sinclair: structs.NewFixedFloat(300)}, {Sinclair: structs.NewFixedFloat(100)}, {Sinclair: structs.NewFixedFloat(200)}}, wantedSlice: []*structs.Lift{{Sinclair: structs.NewFixedFloat(100)}, {Sinclair: structs.NewFixedFloat(200)}, {Sinclair: structs.NewFixedFloat(300)}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SortTotal(tt.args.sliceStructs)
		})
	}
}

func TestSortTotal(t *testing.T) {
	type args struct {
		sliceStructs []*structs.Lift
		wantedSlice  []*structs.Lift
	}
	tests := []struct {
		name string
		args args
	}{
		{name: "NormalSort", args: args{sliceStructs: []*structs.Lift{
			{Total: structs.NewFixedFloat(300)},
			{Total: structs.NewFixedFloat(100)},
			{Total: structs.NewFixedFloat(200)},
		}, wantedSlice: []*structs.Lift{
			{Total: structs.NewFixedFloat(100)},
			{Total: structs.NewFixedFloat(200)},
			{Total: structs.NewFixedFloat(300)},
		}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SortTotal(tt.args.sliceStructs)
		})
	}
}

func Test_getFedDirs(t *testing.T) {
	tests := []struct {
		name        string
		wantFedDirs []string
	}{
		{name: "FedDirs", wantFedDirs: []string{"AUS", "AUT", "CH", "DEN", "EST", "EWF", "FFH", "FIN", "HUN", "IRE", "ISL", "IWF", "KOR", "NVF", "OTHER", "SRB", "SWE", "TUR", "UK", "US", "UZB"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotFederationDirs := getFedDirs(); !reflect.DeepEqual(gotFederationDirs, tt.wantFedDirs) {
				t.Errorf("getFedDirs() = %v, want %v", gotFederationDirs, tt.wantFedDirs)
			}
		})
	}
}

func Test_loadAllFedEvents(t *testing.T) {
	type args struct {
		federation string
	}
	tests := []struct {
		name string
		args args
	}{
		{name: "LoadUKEvents", args: args{federation: "UK"}},
		{name: "LoadNVFEvents", args: args{federation: "NVF"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var eventsData structs.EventsData
			var allLifts structs.AllLifts
			var roster structs.LifterRoster
			loadAllFedEvents(tt.args.federation, &eventsData, &allLifts, &roster)
		})
	}
}

func Test_CreateSingleEvent(t *testing.T) {
	var events structs.EventsData
	var roster structs.LifterRoster
	var lifts structs.AllLifts
	t.Run("CreateSingleEvent", func(t *testing.T) {
		createSingleEvent("AUS", "1000.csv", &events, &lifts, &roster)
		if len(events.Events) != 1 {
			t.Errorf("CreateSingleEvent() = %v, want 1", len(events.Events))
		}
		if len(lifts.Lifts) != 18 {
			t.Errorf("CreateSingleEvent() = %v, want 18", len(lifts.Lifts))
		}
		// check that the lifts have referenced lifters
		for _, lift := range lifts.Lifts {
			if lift.Lifter == nil {
				t.Errorf("CreateSingleEvent() = %v, want referenced lifter", lift.Lifter)
			}
		}
	})
}

func TestRulesChecker_PassesRules(t *testing.T) {
	rules := LoadRules()
	lift := func(bodyweight float64) *structs.Lift {
		return &structs.Lift{Bodyweight: structs.NewFixedFloat(bodyweight), Total: structs.NewFixedFloat(200)}
	}
	if !rules.PassesRules(lift(0)) {
		t.Error("bodyweight 0 (not published) should pass")
	}
	if rules.PassesRules(lift(10)) {
		t.Error("bodyweight under the minimum should fail")
	}
	if !rules.PassesRules(lift(81)) {
		t.Error("a normal bodyweight should pass")
	}
}
