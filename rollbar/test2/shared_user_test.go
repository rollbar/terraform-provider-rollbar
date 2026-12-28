package test2

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
)

var teamUserPath = regexp.MustCompile(`^(/api/1/team/\d+)/user/\d+$`)

// keepUsersInAccount is an HTTP transport that keeps registered users in the
// test account. It does not send requests that remove a user from the Everyone
// team, and answers them as successful.
//
// Destroying a rollbar_user removes the user from every team. A user who leaves
// Everyone leaves the account, and only a person who accepts a new invitation
// can bring them back. Without this, the first test to clean up after
// terraform-provider-test@rollbar.com takes the user away from all later tests.
type keepUsersInAccount struct{}

func (keepUsersInAccount) RoundTrip(req *http.Request) (*http.Response, error) {
	path := teamUserPath.FindStringSubmatch(req.URL.Path)
	if req.Method != http.MethodDelete || path == nil {
		return http.DefaultTransport.RoundTrip(req)
	}

	readTeam := req.Clone(req.Context())
	readTeam.Method = http.MethodGet
	readTeam.URL.Path = path[1]
	resp, err := http.DefaultTransport.RoundTrip(readTeam)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return http.DefaultTransport.RoundTrip(req)
	}
	var team struct {
		Result struct {
			AccessLevel string `json:"access_level"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&team); err != nil {
		return nil, err
	}
	if team.Result.AccessLevel != "everyone" {
		return http.DefaultTransport.RoundTrip(req)
	}

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"err": 0}`)),
		Request:    req,
	}, nil
}
