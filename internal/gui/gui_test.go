package gui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Cd1s/EngineX-OS/pkg/rbconvert"
)

func TestIndexServesControls(t *testing.T) {
	ts := httptest.NewServer(New(nil).Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body := make([]byte, 64*1024)
	n, _ := resp.Body.Read(body)
	page := string(body[:n])
	for _, want := range []string{`<select id="source"`, `<progress`, `>Convert<`, `>Cancel<`} {
		if !strings.Contains(page, want) {
			t.Fatalf("index missing %q", want)
		}
	}
}

func TestDrivesAndConvertLifecycle(t *testing.T) {
	quits := 0
	s := New(func() { quits++ })
	s.discover = func() []rbconvert.Drive {
		return []rbconvert.Drive{{
			Label: "E:",
			Path:  `E:\`,
			Sources: []rbconvert.Source{
				{Kind: rbconvert.SourceOneLibrary, Label: "OneLibrary"},
				{Kind: rbconvert.SourceDeviceLibrary, Label: "Device Library"},
			},
		}}
	}
	started := make(chan rbconvert.Options, 1)
	release := make(chan struct{})
	runConvert = func(ctx context.Context, opt rbconvert.Options) (rbconvert.Result, error) {
		started <- opt
		select {
		case <-release:
		case <-ctx.Done():
			return rbconvert.Result{}, ctx.Err()
		}
		return rbconvert.Result{Tracks: 12, Playlists: 2}, nil
	}
	t.Cleanup(func() { runConvert = rbconvert.Convert })

	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/drives")
	if err != nil {
		t.Fatal(err)
	}
	var dr struct {
		Drives []rbconvert.Drive `json:"drives"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&dr); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(dr.Drives) != 1 || len(dr.Drives[0].Sources) != 2 {
		t.Fatalf("drives = %+v, want one drive with 2 libraries", dr.Drives)
	}
	if got := dr.Drives[0].OptionLabel(dr.Drives[0].Sources[1]); got != "E: - Device Library" {
		t.Fatalf("option label = %q", got)
	}

	// Invalid selection is refused.
	bad, err := http.Post(ts.URL+"/api/convert", "application/json", strings.NewReader(`{"drive":9,"kind":0}`))
	if err != nil {
		t.Fatal(err)
	}
	bad.Body.Close()
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad selection status = %d, want 400", bad.StatusCode)
	}

	// Start conversion of E: - Device Library.
	ok, err := http.Post(ts.URL+"/api/convert", "application/json", strings.NewReader(`{"drive":0,"kind":1}`))
	if err != nil {
		t.Fatal(err)
	}
	ok.Body.Close()
	if ok.StatusCode != http.StatusOK {
		t.Fatalf("convert status = %d", ok.StatusCode)
	}
	select {
	case opt := <-started:
		if opt.Drive != `E:\` || opt.Source != rbconvert.SourceDeviceLibrary {
			t.Fatalf("convert options = %+v", opt)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("convert did not start")
	}

	// While running, status is running and a second Convert is rejected.
	st := getStatus(t, ts.URL)
	if !st.Running {
		t.Fatal("status should be running")
	}
	busy, err := http.Post(ts.URL+"/api/convert", "application/json", strings.NewReader(`{"drive":0,"kind":0}`))
	if err != nil {
		t.Fatal(err)
	}
	busy.Body.Close()
	if busy.StatusCode != http.StatusConflict {
		t.Fatalf("second convert status = %d, want 409", busy.StatusCode)
	}

	// Cancel stops the running conversion.
	cancelResp, err := http.Post(ts.URL+"/api/cancel", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	cancelResp.Body.Close()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st = getStatus(t, ts.URL)
		if !st.Running {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if st.Running || st.Message == "" {
		t.Fatalf("expected cancelled status, got %+v", st)
	}

	// Complete a second conversion normally.
	ok, _ = http.Post(ts.URL+"/api/convert", "application/json", strings.NewReader(`{"drive":0,"kind":0}`))
	ok.Body.Close()
	<-started
	close(release)
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st = getStatus(t, ts.URL)
		if !st.Running && st.Result != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if st.Result == nil || st.Result.Tracks != 12 {
		t.Fatalf("expected finished result, got %+v", st)
	}

	quitResp, err := http.Post(ts.URL+"/api/quit", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	quitResp.Body.Close()
	if quits != 1 {
		t.Fatalf("quit calls = %d, want 1", quits)
	}
}

func TestNoCompatibleDriveReported(t *testing.T) {
	s := New(nil)
	s.discover = func() []rbconvert.Drive { return nil }
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/drives")
	if err != nil {
		t.Fatal(err)
	}
	var dr struct {
		Drives []rbconvert.Drive `json:"drives"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&dr); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(dr.Drives) != 0 {
		t.Fatalf("drives = %+v, want empty", dr.Drives)
	}
	bad, _ := http.Post(ts.URL+"/api/convert", "application/json", strings.NewReader(`{"drive":0,"kind":0}`))
	bad.Body.Close()
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", bad.StatusCode)
	}
}

func getStatus(t *testing.T, base string) status {
	t.Helper()
	resp, err := http.Get(base + "/api/status")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st status
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	return st
}
