package structs

type WeightClass struct {
	Gender   string
	Upper    FixedFloat
	Lower    FixedFloat
	DateFrom string
	DateTo   string
}

type ContainerTime struct {
	Hour int `json:"hour"`
	Min  int `json:"min"`
	Sec  int `json:"sec"`
}

type NameSearchResults struct {
	// todo: refactor this so we don't have to worry about case sensitivity on the items within the slice
	Names []NameSearch `json:"names"`
	Total int          `json:"total"`
}

type NameSimilarity struct {
	NameStr    string  `json:"name"`
	Federation string  `json:"federation"`
	Gender     string  `json:"gender"`
	Age        int     `json:"age,omitempty"` // omitted when unknown; never a date of birth
	Score      float32 `json:"score"`
}

type NameSimilarityResults struct {
	Names []NameSimilarity `json:"names"`
	Total int              `json:"total"`
}

type RivalsResult struct {
	Rivals []Rival `json:"rivals"`
	Total  int     `json:"total"`
}

type Rival struct {
	Position   int        `json:"position"`
	BestSnatch FixedFloat `json:"best_snatch"`
	BestCJ     FixedFloat `json:"best_cj"`
	Total      FixedFloat `json:"total"`
	Lifter     string     `json:"lifter"`
	Federation string     `json:"federation"`
}

type RivalsCombined struct {
	FederationRivals RivalsResult `json:"federationrivals"`
	CombinedRivals   RivalsResult `json:"combinedrivals"`
}

type NameSearch struct {
	NameStr        string `json:"name"`
	Gender         string `json:"gender"`
	Federation     string `json:"federation"`
	LastActive     string `json:"last_active"`
	Disambiguation *int   `json:"disambiguation,omitempty"`
}

type LifterHistory struct {
	NameStr string  `json:"name"`
	Lifts   []*Lift `json:"lifts"`
}

type LifterStats struct {
	BestSnatch       FixedFloat `json:"best_snatch"`
	BestCJ           FixedFloat `json:"best_cj"`
	BestTotal        FixedFloat `json:"best_total"`
	MakeRateSnatches []int      `json:"make_rate_snatches"`
	MakeRateCJ       []int      `json:"make_rate_cj"`
}

type LeaderboardData struct {
	AllTotals    []*Lift
	AllSinclairs []*Lift
}

// LeaderboardPayload Incoming request payload
type LeaderboardPayload struct {
	Start       int    `form:"start"`
	Stop        int    `form:"stop"`
	SortBy      string `form:"sortby"`
	Federation  string `form:"federation"`
	WeightClass string `form:"weightclass"`
	Year        string `form:"year"`
	StartDate   string `form:"startdate"`
	EndDate     string `form:"enddate"`
}

type SearchLeaderboardRequest struct {
	ActiveQuery LeaderboardPayload `json:"active_query"`
	LifterData  []NameSearch       `json:"lifter_data"`
}

type SearchResult struct {
	Name       string `json:"name"`
	Federation string `json:"federation"`
}

type SearchLeaderboardResult struct {
	LifterData map[int]SearchResult `json:"lifter_data"`
	Query      LeaderboardPayload   `json:"query"`
}

type EventsData struct {
	Events []*Event `json:"events"`
}

type Event struct {
	Name       string  `json:"name"`
	Date       string  `json:"date"`
	Federation string  `json:"federation"`
	CSVID      string  `json:"id"`
	Results    []*Lift `json:"-"`
}

type LifterRoster struct {
	Lifters []*Lifter `json:"lifters"`
	index   map[string]*Lifter
}

type Lifter struct {
	Gender            string `json:"gender"`
	Name              string `json:"name"`
	currentAge        int
	Disambiguation    int     `json:"disambiguation"`
	PrimaryFederation string  `json:"federation"`
	Lifts             []*Lift `json:"-"` // back-reference; would cycle through Lift.Lifter
}

type AllLifts struct {
	Lifts []*Lift `json:"lifts"`
}

type Lift struct {
	Event      *Event  `json:"event"` // parent; already the context when nested under Event.Results/EventResponse
	Lifter     *Lifter `json:"lifter"`
	ageOnDay   int
	Category   string     `json:"category"`
	Bodyweight FixedFloat `json:"bodyweight"`
	Sn1        FixedFloat `json:"snatch_1"`
	Sn2        FixedFloat `json:"snatch_2"`
	Sn3        FixedFloat `json:"snatch_3"`
	CJ1        FixedFloat `json:"cj_1"`
	CJ2        FixedFloat `json:"cj_2"`
	CJ3        FixedFloat `json:"cj_3"`
	BestSn     FixedFloat `json:"best_snatch"`
	BestCJ     FixedFloat `json:"best_cj"`
	Total      FixedFloat `json:"total"`
	Sinclair   FixedFloat `json:"sinclair"` // todo: change this to a key:value so we can differentiate between qpoints, sinclair etc.
}

type LeaderboardResponse struct {
	Size int     `json:"size"`
	Data []*Lift `json:"data"`
}

type EventSearch struct {
	StartDate string `json:"startdate"`
	EndDate   string `json:"enddate"`
}

type SingleEvent struct {
	Federation string `json:"federation"`
	ID         string `json:"id"`
}

type EventsList struct {
	Events []EventListItem `json:"events"`
}

type EventListItem struct {
	*Event
	Participants int `json:"participants"`
}
