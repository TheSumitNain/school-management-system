package schooltime

import (
	"errors"
	"testing"
)

func TestValidateIdentifier(t *testing.T) {
	tests := []struct {
		name string
		value string
		wantErr bool
	}{
		{name:"region timezone",value:"Asia/Kolkata"},
		{name:"regional alias",value:"US/Eastern"},
		{name:"europe timezone",value:"Europe/London"},
		{name:"unknown",value:"Mars/Olympus",wantErr:true},
		{name:"blank",value:"",wantErr:true},
		{name:"leading whitespace",value:" Asia/Kolkata",wantErr:true},
		{name:"trailing whitespace",value:"Asia/Kolkata ",wantErr:true},
		{name:"local",value:"Local",wantErr:true},
		{name:"UTC abbreviation",value:"UTC",wantErr:true},
		{name:"IST abbreviation",value:"IST",wantErr:true},
		{name:"EST abbreviation",value:"EST",wantErr:true},
		{name:"numeric offset",value:"+0530",wantErr:true},
		{name:"colon offset",value:"+05:30",wantErr:true},
	}
	for _, tt := range tests {
		t.Run(tt.name,func(t *testing.T){
			err:=ValidateIdentifier(tt.value)
			if tt.wantErr && !errors.Is(err,ErrInvalidTimeZone) { t.Fatalf("error=%v, want ErrInvalidTimeZone",err) }
			if !tt.wantErr && err!=nil { t.Fatalf("unexpected error: %v",err) }
		})
	}
}
