package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anton-Babaskin/MoveMailbox/internal/jobs"
)

func TestManagerErrorsKeepCodesAndNeverExposeDetails(t *testing.T) {
	const detail = "dial tcp 10.0.0.5:8090: synthetic-secret"
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	for _, test := range []struct {
		err    error
		status int
		code   string
	}{
		{jobs.ErrJobNotFound, http.StatusNotFound, "job.not_found"},
		{jobs.ErrJobFinished, http.StatusConflict, "job.finished"},
		{jobs.ErrJobLimitReached, http.StatusTooManyRequests, "job.limit_reached"},
		{jobs.ErrOwnerJobLimitReached, http.StatusTooManyRequests, "session.job_limit_reached"},
		{jobs.ErrEngineUnavailable, http.StatusServiceUnavailable, "engine.unavailable"},
		{jobs.ErrManagerShuttingDown, http.StatusServiceUnavailable, "manager.shutting_down"},
		{jobs.ErrPersistenceUnavailable, http.StatusServiceUnavailable, "storage.unavailable"},
		{jobs.ErrStopUnconfirmed, http.StatusServiceUnavailable, "worker.stop_unconfirmed"},
		// The gateway always supplies an owner, so a missing one is our defect.
		{jobs.ErrOwnerRequired, http.StatusInternalServerError, "internal.error"},
		{errors.New("unexpected"), http.StatusInternalServerError, "internal.error"},
	} {
		t.Run(test.code+"/"+test.err.Error(), func(t *testing.T) {
			logs.Reset()
			response := httptest.NewRecorder()
			writeManagerError(response, "start", fmt.Errorf("%w: %s", test.err, detail))
			var body struct {
				Error struct{ Code, Message string }
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if response.Code != test.status || body.Error.Code != test.code || body.Error.Message == "" {
				t.Errorf("got %d %+v, want %d %s", response.Code, body.Error, test.status, test.code)
			}
			for _, fragment := range []string{"10.0.0.5", "synthetic-secret"} {
				if strings.Contains(response.Body.String(), fragment) || strings.Contains(logs.String(), fragment) {
					t.Errorf("detail leaked: body=%s log=%s", response.Body.String(), logs.String())
				}
			}
			if unexpected := test.status == http.StatusInternalServerError; unexpected != strings.Contains(logs.String(), "start") {
				t.Errorf("log = %q, want an entry only for unexpected errors", logs.String())
			}
		})
	}
}
