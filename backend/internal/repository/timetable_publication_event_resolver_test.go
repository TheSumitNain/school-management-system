package repository

import "testing"

func lifecycleEvent(id, schoolID int64, kind string, publicationID int64, predecessor *int64, date string) TimetablePublicationLifecycleEvent {
	return TimetablePublicationLifecycleEvent{ID:id,SchoolID:schoolID,EventType:kind,PublicationID:publicationID,PredecessorEventID:predecessor,EffectiveSchoolDate:date}
}

func TestResolveTimetablePublicationForDateFromLifecycleSupportsSameVersionEpisodes(t *testing.T) {
	first:=publication(10,1,"school_default",nil,"all_week",127,0,"2026-04-01")
	first.EndDate="2027-03-31"
	second:=publication(11,1,"school_default",nil,"all_week",127,0,"2026-10-01")
	second.EndDate="2027-03-31"
	withdrawn:=lifecycleEvent(2,1,"withdrawn",10,func()*int64{v:=int64(1);return &v}(),"2026-08-15")
	publishedAgain:=lifecycleEvent(3,1,"published",11,func()*int64{v:=int64(2);return &v}(),"2026-10-01")
	root:=lifecycleEvent(1,1,"published",10,nil,"2026-04-01")
	events:=[]TimetablePublicationLifecycleEvent{publishedAgain,root,withdrawn}

	cases:=[]struct{name,date string;want int64;wantNil bool}{
		{"before withdrawal","2026-08-14",10,false},
		{"withdrawal date is inclusive and has no fallback","2026-08-15",0,true},
		{"gap remains empty","2026-09-01",0,true},
		{"same version new episode applies later","2026-10-01",11,false},
	}
	for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
		got,err:=ResolveTimetablePublicationForDateFromLifecycle([]TimetablePublication{first,second},events,1,7,22,tc.date,"2026-04-01","2027-04-01")
		if err!=nil{t.Fatal(err)}
		if tc.wantNil{if got!=nil{t.Fatalf("got %+v, want nil",got)};return}
		if got==nil||got.ID!=tc.want{t.Fatalf("got %+v, want publication %d",got,tc.want)}
	})}
}

func TestResolveLatestTimetablePublicationFromLifecycleDoesNotFallback(t *testing.T) {
	first:=publication(10,1,"school_default",nil,"all_week",127,0,"2026-04-01")
	second:=publication(11,1,"school_default",nil,"all_week",127,0,"2026-10-01")
	one:=int64(1); two:=int64(2)
	events:=[]TimetablePublicationLifecycleEvent{
		lifecycleEvent(1,1,"published",10,nil,"2026-04-01"),
		lifecycleEvent(2,1,"withdrawn",10,&one,"2026-08-15"),
		lifecycleEvent(3,1,"published",11,&two,"2026-10-01"),
	}
	got,err:=ResolveLatestTimetablePublicationFromLifecycle([]TimetablePublication{first,second},events,1,7)
	if err!=nil{t.Fatal(err)}
	if got==nil||got.ID!=11{t.Fatalf("latest=%+v, want new episode 11",got)}
	events=append(events,lifecycleEvent(4,1,"withdrawn",11,func()*int64{v:=int64(3);return &v}(),"2026-11-01"))
	got,err=ResolveLatestTimetablePublicationFromLifecycle([]TimetablePublication{first,second},events,1,7)
	if err!=nil{t.Fatal(err)}
	if got!=nil{t.Fatalf("withdrawn latest episode=%+v, want nil",got)}
}

func TestLifecycleResolverRejectsForksAndOrphanWithdrawals(t *testing.T) {
	p:=publication(10,1,"school_default",nil,"all_week",127,0,"2026-04-01")
	p.EndDate="2027-03-31"
	one:=int64(1)
	cases:=[]struct{name string;events []TimetablePublicationLifecycleEvent}{
		{"fork",[]TimetablePublicationLifecycleEvent{lifecycleEvent(1,1,"published",10,nil,"2026-04-01"),lifecycleEvent(2,1,"withdrawn",10,&one,"2026-05-01"),lifecycleEvent(3,1,"withdrawn",10,&one,"2026-06-01")}},
		{"orphan withdrawal",[]TimetablePublicationLifecycleEvent{lifecycleEvent(1,1,"withdrawn",10,nil,"2026-05-01")}},
		{"unknown event type",[]TimetablePublicationLifecycleEvent{lifecycleEvent(1,1,"deleted",10,nil,"2026-05-01")}},
		{"missing predecessor",[]TimetablePublicationLifecycleEvent{lifecycleEvent(2,1,"published",10,&one,"2026-04-01")}},
	}
	for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
		if _,err:=ResolveTimetablePublicationForDateFromLifecycle([]TimetablePublication{p},tc.events,1,7,22,"2026-06-01","2026-04-01","2027-04-01");err==nil{t.Fatal("expected fail-closed lifecycle validation")}
	})}
}

func TestTimetableLifecycleHasPublishedEpisodeOnOrBefore(t *testing.T) {
	one := int64(1)
	events := []TimetablePublicationLifecycleEvent{
		lifecycleEvent(1, 1, "published", 10, nil, "2026-04-01"),
		lifecycleEvent(2, 1, "withdrawn", 10, &one, "2026-08-15"),
	}
	cases := []struct {
		name string
		date string
		want bool
	}{
		{name: "before first publication keeps legacy baseline", date: "2026-03-31", want: false},
		{name: "publication effective date closes legacy baseline", date: "2026-04-01", want: true},
		{name: "withdrawal does not restore legacy baseline", date: "2026-08-15", want: true},
		{name: "later date remains after publication history", date: "2026-09-01", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := timetableLifecycleHasPublishedEpisodeOnOrBefore(events, 1, tc.date)
			if err != nil { t.Fatal(err) }
			if got != tc.want { t.Fatalf("got %v, want %v", got, tc.want) }
		})
	}
	if _, err := timetableLifecycleHasPublishedEpisodeOnOrBefore(events, 2, "2026-09-01"); err == nil {
		t.Fatal("expected cross-school lifecycle event to fail closed")
	}
	if _, err := timetableLifecycleHasPublishedEpisodeOnOrBefore(events, 1, "not-a-date"); err == nil {
		t.Fatal("expected invalid date to fail")
	}
}


func TestResolveTimetablePublicationForDateFromLifecycleAllowsValidSameDayReplacement(t *testing.T) {
	first := publication(10, 1, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	first.EndDate = "2027-03-31"
	second := publication(11, 1, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	second.EndDate = "2027-03-31"
	one, two := int64(1), int64(2)
	events := []TimetablePublicationLifecycleEvent{
		lifecycleEvent(1, 1, "published", 10, nil, "2026-04-01"),
		lifecycleEvent(2, 1, "withdrawn", 10, &one, "2026-04-01"),
		lifecycleEvent(3, 1, "published", 11, &two, "2026-04-01"),
	}

	got, err := ResolveTimetablePublicationForDateFromLifecycle(
		[]TimetablePublication{first, second}, events, 1, 7, 22,
		"2026-04-01", "2026-04-01", "2027-04-01",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != 11 {
		t.Fatalf("got %+v, want same-day successor publication 11", got)
	}
}

func TestResolveTimetablePublicationForDateFromLifecycleRejectsInvalidSameDayReplacement(t *testing.T) {
	first := publication(10, 1, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	first.EndDate = "2027-03-31"
	second := publication(11, 1, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	second.EndDate = "2027-03-31"
	one, two := int64(1), int64(2)
	cases := []struct {
		name   string
		events []TimetablePublicationLifecycleEvent
	}{
		{
			name: "duplicate active same-day publication",
			events: []TimetablePublicationLifecycleEvent{
				lifecycleEvent(1, 1, "published", 10, nil, "2026-04-01"),
				lifecycleEvent(2, 1, "published", 11, &one, "2026-04-01"),
			},
		},
		{
			name: "withdrawal appended after successor",
			events: []TimetablePublicationLifecycleEvent{
				lifecycleEvent(1, 1, "published", 10, nil, "2026-04-01"),
				lifecycleEvent(2, 1, "published", 11, &one, "2026-04-01"),
				lifecycleEvent(3, 1, "withdrawn", 10, &two, "2026-04-01"),
			},
		},
		{
			name: "withdrawal effective after successor date",
			events: []TimetablePublicationLifecycleEvent{
				lifecycleEvent(1, 1, "published", 10, nil, "2026-04-01"),
				lifecycleEvent(2, 1, "withdrawn", 10, &one, "2026-04-02"),
				lifecycleEvent(3, 1, "published", 11, &two, "2026-04-01"),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ResolveTimetablePublicationForDateFromLifecycle(
				[]TimetablePublication{first, second}, tc.events, 1, 7, 22,
				"2026-04-01", "2026-04-01", "2027-04-01",
			); err == nil {
				t.Fatal("expected invalid same-day replacement to fail closed")
			}
		})
	}
}

func TestResolveTimetablePublicationForDateFromLifecycleAllowsMultipleClosedSameDayEpisodes(t *testing.T) {
	first := publication(10, 1, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	first.EndDate = "2027-03-31"
	second := publication(11, 1, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	second.EndDate = "2027-03-31"
	third := publication(12, 1, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	third.EndDate = "2027-03-31"
	one, two, three, four := int64(1), int64(2), int64(3), int64(4)
	events := []TimetablePublicationLifecycleEvent{
		lifecycleEvent(1, 1, "published", 10, nil, "2026-04-01"),
		lifecycleEvent(2, 1, "withdrawn", 10, &one, "2026-04-01"),
		lifecycleEvent(3, 1, "published", 11, &two, "2026-04-01"),
		lifecycleEvent(4, 1, "withdrawn", 11, &three, "2026-04-01"),
		lifecycleEvent(5, 1, "published", 12, &four, "2026-04-01"),
	}
	got, err := ResolveTimetablePublicationForDateFromLifecycle(
		[]TimetablePublication{first, second, third}, events, 1, 7, 22,
		"2026-04-01", "2026-04-01", "2027-04-01",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != 12 {
		t.Fatalf("got %+v, want final same-day publication 12", got)
	}
}

func TestResolveTimetablePublicationForDateFromLifecycleExpiresAfterConfiguredEndDate(t *testing.T) {
	first := publication(10, 1, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	first.EndDate = "2026-12-31"
	next := publication(11, 1, "school_default", nil, "all_week", 127, 0, "2027-02-01")
	next.EndDate = "2027-03-31"

	events := []TimetablePublicationLifecycleEvent{
		lifecycleEvent(1, 1, "published", 10, nil, "2026-04-01"),
		lifecycleEvent(2, 1, "published", 11, func() *int64 { value := int64(1); return &value }(), "2027-02-01"),
	}

	cases := []struct {
		name       string
		date       string
		wantID     int64
		wantNil    bool
	}{
		{name: "configured end date remains inclusive", date: "2026-12-31", wantID: 10},
		{name: "day after end date is an empty gap", date: "2027-01-01", wantNil: true},
		{name: "future timetable starts on its configured date", date: "2027-02-01", wantID: 11},
		{name: "no fallback to expired timetable before next start", date: "2027-01-31", wantNil: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveTimetablePublicationForDateFromLifecycle(
				[]TimetablePublication{first, next}, events, 1, 7, 22,
				tc.date, "2026-04-01", "2027-04-01",
			)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantNil {
				if got != nil {
					t.Fatalf("got publication %+v, want no timetable", got)
				}
				return
			}
			if got == nil || got.ID != tc.wantID {
				t.Fatalf("got publication %+v, want publication %d", got, tc.wantID)
			}
		})
	}
}

