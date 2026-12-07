package apiserver

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestMetricResult(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{http.StatusOK, "success"},
		{http.StatusCreated, "success"},
		{http.StatusBadRequest, "error"},
		{http.StatusForbidden, "error"},
		{http.StatusInternalServerError, "error"},
		{http.StatusBadGateway, "error"},
	}
	for _, tc := range cases {
		if got := metricResult(tc.code); got != tc.want {
			t.Errorf("metricResult(%d) = %q, want %q", tc.code, got, tc.want)
		}
	}
}

func TestObserveRequestRecordsMetrics(t *testing.T) {
	// The metrics are registered globally in init(); simply ensure observing
	// does not panic for both success and error paths.
	observeRequest("count", "list", http.StatusOK, time.Now())
	observeRequest("transaction", "create", http.StatusInternalServerError, time.Now())
	observeRequest("query", "create", 0, time.Now()) // unset status defaults to 200
}

func TestObserveRequestErrorBranchIncrementsErrorCounter(t *testing.T) {
	before := testutil.ToFloat64(errorsTotal.WithLabelValues("count", "list", "404"))
	observeRequest("count", "list", http.StatusNotFound, time.Now())
	after := testutil.ToFloat64(errorsTotal.WithLabelValues("count", "list", "404"))
	if after != before+1 {
		t.Errorf("errorsTotal not incremented: before=%v after=%v", before, after)
	}

	// success must not touch the error counter
	before = testutil.ToFloat64(errorsTotal.WithLabelValues("count", "list", "200"))
	observeRequest("count", "list", http.StatusOK, time.Now())
	if got := testutil.ToFloat64(errorsTotal.WithLabelValues("count", "list", "200")); got != before {
		t.Errorf("errorsTotal changed on success: before=%v after=%v", before, got)
	}
}

func TestObserveBackendErrorBranch(t *testing.T) {
	before := testutil.ToFloat64(backendRequestsTotal.WithLabelValues("harikube", "put", metricResultError))
	observeBackend("harikube", "put", errors.New("boom"), time.Now())
	if got := testutil.ToFloat64(backendRequestsTotal.WithLabelValues("harikube", "put", metricResultError)); got != before+1 {
		t.Errorf("backendRequestsTotal error not incremented: before=%v after=%v", before, got)
	}

	before = testutil.ToFloat64(backendRequestsTotal.WithLabelValues("harikube", "put", metricResultSuccess))
	observeBackend("harikube", "put", nil, time.Now())
	if got := testutil.ToFloat64(backendRequestsTotal.WithLabelValues("harikube", "put", metricResultSuccess)); got != before+1 {
		t.Errorf("backendRequestsTotal success not incremented: before=%v after=%v", before, got)
	}
}
