package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

func TestMapFieldReportErrorsForActivityScope(t *testing.T) {
	for _, test := range []struct {
		err  error
		want int
	}{
		{err: repositories.ErrActivityProjectMismatch, want: http.StatusBadRequest},
		{err: repositories.ErrTargetClosedForUpdates, want: http.StatusBadRequest},
		{err: repositories.ErrActivityNotFound, want: http.StatusNotFound},
	} {
		recorder := httptest.NewRecorder()
		mapFieldReportError(recorder, test.err)
		if recorder.Code != test.want {
			t.Errorf("mapFieldReportError(%v) = %d; want %d", test.err, recorder.Code, test.want)
		}
	}
}
