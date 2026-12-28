package gochimp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMessageSearchDates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var params map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
			t.Error(err)
			return
		}
		if params["date_from"] != "2024-02-29" || params["date_to"] != "2024-03-01" {
			t.Errorf("unexpected search dates: %v to %v", params["date_from"], params["date_to"])
		}
		fmt.Fprint(w, "[]")
	}))
	defer server.Close()

	api := &MandrillAPI{endpoint: server.URL}
	start := time.Date(2024, 2, 29, 23, 45, 0, 0, time.FixedZone("west", -5*60*60))
	_, err := api.MessageSearch(SearchRequest{
		DateFrom: APITime{start},
		DateTo:   APITime{start.Add(24 * time.Hour)},
	})
	if err != nil {
		t.Fatal(err)
	}
}
