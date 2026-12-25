package repository

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

type timetableWorkspaceBoundaryRow struct {
	hidden bool
	err error
}

func (r timetableWorkspaceBoundaryRow) Scan(dest ...any) error {
	if r.err != nil { return r.err }
	if len(dest) != 1 { return errors.New("unexpected workspace predicate scan shape") }
	value, ok := dest[0].(*bool)
	if !ok { return errors.New("workspace predicate scan target is not bool") }
	*value = r.hidden
	return nil
}

type timetableWorkspaceBoundaryQueryer struct {
	row timetableWorkspaceBoundaryRow
	query string
	args []any
}

func (q *timetableWorkspaceBoundaryQueryer) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	q.query = query
	q.args = append([]any(nil), args...)
	return q.row
}

func TestRejectTimetableWorkspaceChildFailsClosedAndUsesRestrictedPredicate(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		row timetableWorkspaceBoundaryRow
		want error
	}{
		{name:"registered child denied regardless of workspace state",row:timetableWorkspaceBoundaryRow{hidden:true},want:ErrTimetableAccessDenied},
		{name:"ordinary version allowed",row:timetableWorkspaceBoundaryRow{hidden:false},want:nil},
		{name:"predicate failure fails closed",row:timetableWorkspaceBoundaryRow{err:errors.New("database unavailable")},want:errors.New("database unavailable")},
	}
	for _,tt:=range tests {
		t.Run(tt.name,func(t *testing.T){
			q:=&timetableWorkspaceBoundaryQueryer{row:tt.row}
			err:=rejectTimetableWorkspaceChild(ctx,q,12,34,56)
			if tt.want==nil {
				if err!=nil { t.Fatalf("guard error=%v, want nil",err) }
			} else if errors.Is(tt.want,ErrTimetableAccessDenied) {
				if !errors.Is(err,ErrTimetableAccessDenied) { t.Fatalf("guard error=%v, want access denied",err) }
			} else if err==nil || !strings.Contains(err.Error(),"database unavailable") {
				t.Fatalf("guard error=%v, want wrapped database error",err)
			}
			if !strings.Contains(q.query,"is_timetable_published_edit_workspace_child") {
				t.Fatalf("guard query=%q does not use the restricted predicate",q.query)
			}
			if len(q.args)!=3 || q.args[0]!=int64(12) || q.args[1]!=int64(34) || q.args[2]!=int64(56) {
				t.Fatalf("predicate args=%v, want school/year/version 12/34/56",q.args)
			}
		})
	}
}
