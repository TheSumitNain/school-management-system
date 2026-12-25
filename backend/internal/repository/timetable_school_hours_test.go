package repository

import "testing"

func TestNormalizeTimetableSchoolHours(t *testing.T) {
	tests := []struct {
		name string
		start *string
		end *string
		wantStart string
		wantEnd string
		wantErr bool
	}{
		{name:"both unset",wantStart:"",wantEnd:""},
		{name:"valid range",start:ptrString("08:15"),end:ptrString("14:10"),wantStart:"08:15",wantEnd:"14:10"},
		{name:"trimmed values",start:ptrString(" 08:15 "),end:ptrString(" 14:10 "),wantStart:"08:15",wantEnd:"14:10"},
		{name:"missing dismissal",start:ptrString("08:15"),wantErr:true},
		{name:"missing first bell",end:ptrString("14:10"),wantErr:true},
		{name:"same time",start:ptrString("08:15"),end:ptrString("08:15"),wantErr:true},
		{name:"end before start",start:ptrString("14:10"),end:ptrString("08:15"),wantErr:true},
		{name:"invalid format",start:ptrString("8:15"),end:ptrString("14:10"),wantErr:true},
	}
	for _,test:=range tests {
		t.Run(test.name,func(t *testing.T) {
			start,end,err:=normalizeTimetableSchoolHours(test.start,test.end)
			if (err!=nil)!=test.wantErr { t.Fatalf("error=%v wantErr=%t",err,test.wantErr) }
			if test.wantErr { return }
			gotStart,gotEnd:="",""
			if start!=nil { gotStart=*start }
			if end!=nil { gotEnd=*end }
			if gotStart!=test.wantStart || gotEnd!=test.wantEnd {
				t.Fatalf("normalized hours=(%q,%q), want (%q,%q)",gotStart,gotEnd,test.wantStart,test.wantEnd)
			}
		})
	}
}

func ptrString(value string) *string { return &value }
