/*
Copyright 2026 Richard Kosegi

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package maintenance

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rkosegi/pihole-cli/pkg/api"
	"github.com/rkosegi/pihole-cli/pkg/common"
	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/samber/lo"
)

// fakePihole is minimal in-memory Pi-hole API, which records all write requests.
type fakePihole struct {
	groups  []api.GroupDetail
	clients []api.ClientDetail
	domains []api.DomainDetail
	nextId  int
	writes  []string
	// name of group, whose deletion fails
	failDelete string
}

func (f *fakePihole) handler(t *testing.T) http.Handler {
	writeJson := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	record := func(r *http.Request) []byte {
		b, _ := io.ReadAll(r.Body)
		f.writes = append(f.writes, r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(b)))
		return b
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /groups", func(w http.ResponseWriter, r *http.Request) {
		writeJson(w, http.StatusOK, api.GroupList{Groups: new(slices.Clone(f.groups))})
	})
	mux.HandleFunc("POST /groups", func(w http.ResponseWriter, r *http.Request) {
		var req api.GroupAddRequest
		if err := json.Unmarshal(record(r), &req); err != nil {
			t.Fatal(err)
		}
		f.nextId++
		f.groups = append(f.groups, api.GroupDetail{Id: new(f.nextId), Name: new(req.Name)})
		writeJson(w, http.StatusCreated, api.GroupAddResponse{})
	})
	mux.HandleFunc("PUT /groups/{name}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		writeJson(w, http.StatusOK, api.GroupAddResponse{})
	})
	mux.HandleFunc("GET /clients", func(w http.ResponseWriter, r *http.Request) {
		writeJson(w, http.StatusOK, api.ClientList{Clients: new(slices.Clone(f.clients))})
	})
	mux.HandleFunc("POST /clients", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		writeJson(w, http.StatusCreated, api.ClientAddResponse{})
	})
	mux.HandleFunc("PUT /clients/{name}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		writeJson(w, http.StatusOK, api.ClientList{})
	})
	mux.HandleFunc("GET /domains", func(w http.ResponseWriter, r *http.Request) {
		writeJson(w, http.StatusOK, api.DomainList{Domains: new(slices.Clone(f.domains))})
	})
	mux.HandleFunc("POST /domains/{type}/{kind}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		writeJson(w, http.StatusCreated, api.DomainListResponseObject{})
	})
	mux.HandleFunc("PUT /domains/{type}/{kind}/{name}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		writeJson(w, http.StatusOK, api.DomainListResponseObject{})
	})
	mux.HandleFunc("DELETE /clients/{name}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		n := len(f.clients)
		f.clients = slices.DeleteFunc(f.clients, func(c api.ClientDetail) bool { return c.Client == r.PathValue("name") })
		w.WriteHeader(lo.Ternary(n == len(f.clients), http.StatusNotFound, http.StatusNoContent))
	})
	mux.HandleFunc("DELETE /domains/{type}/{kind}/{name}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		n := len(f.domains)
		f.domains = slices.DeleteFunc(f.domains, func(d api.DomainDetail) bool {
			return d.Type == r.PathValue("type") && d.Kind == r.PathValue("kind") && d.Domain == r.PathValue("name")
		})
		w.WriteHeader(lo.Ternary(n == len(f.domains), http.StatusNotFound, http.StatusNoContent))
	})
	mux.HandleFunc("DELETE /groups/{name}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		if r.PathValue("name") == f.failDelete {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		n := len(f.groups)
		f.groups = slices.DeleteFunc(f.groups, func(g api.GroupDetail) bool { return *g.Name == r.PathValue("name") })
		w.WriteHeader(lo.Ternary(n == len(f.groups), http.StatusNotFound, http.StatusNoContent))
	})
	return mux
}

func grp(id int, name string) api.GroupDetail {
	return api.GroupDetail{Id: new(id), Name: new(name), Enabled: new(true)}
}

// newFixture returns target instance with groups "Default"(0) and "iot"(3), one client and one domain,
// and backup file content, where "iot" has ID 2 and "kids" ID 1.
func newFixture() (*fakePihole, *backupContainer) {
	f := &fakePihole{
		nextId:  9,
		groups:  []api.GroupDetail{grp(0, "Default"), grp(3, "iot")},
		clients: []api.ClientDetail{{Id: 1, Client: "10.0.0.2", Groups: new([]int{0})}},
		domains: []api.DomainDetail{{Id: 1, Domain: "a.com", Type: "allow", Kind: "exact", Groups: []int{0}}},
	}
	o := &backupContainer{
		Groups: []api.GroupDetail{grp(0, "Default"), grp(1, "kids"), grp(2, "iot")},
		Clients: []api.ClientDetail{
			{Id: 5, Client: "10.0.0.1", Groups: new([]int{1, 0})},
			{Id: 6, Client: "10.0.0.2", Groups: new([]int{2})},
		},
		Domains: []api.DomainDetail{
			{Id: 7, Domain: "example.com", Type: "deny", Kind: "exact", Enabled: true, Groups: []int{2, 1}},
			{Id: 8, Domain: "a.com", Type: "allow", Kind: "exact", Enabled: true, Groups: []int{1}},
			// same domain in another list is different object
			{Id: 9, Domain: "a.com", Type: "deny", Kind: "regex", Enabled: true, Groups: []int{0}},
		},
	}
	return f, o
}

func newRunner(t *testing.T, f *fakePihole, dry bool) opRunner {
	srv := httptest.NewServer(f.handler(t))
	t.Cleanup(srv.Close)
	cl, err := common.NewClientWithResponses(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return opRunner{ctx: context.Background(), api: cl, out: io.Discard, dry: dry}
}

func runImport(t *testing.T, f *fakePihole, o *backupContainer, dry, replace bool) error {
	im := &importer{opRunner: newRunner(t, f, dry), replace: replace}
	return im.run(o, o.Groups)
}

func assertWrites(t *testing.T, got []string, expected ...string) {
	t.Helper()
	if !slices.Equal(got, expected) {
		t.Fatalf("unexpected writes\n got: %s\nwant: %s", strings.Join(got, "\n      "),
			strings.Join(expected, "\n      "))
	}
}

func TestImportCreatesMissingOnly(t *testing.T) {
	f, o := newFixture()
	if err := runImport(t, f, o, false, false); err != nil {
		t.Fatal(err)
	}
	// "kids" gets ID 10 on target, "iot" is 3
	assertWrites(t, f.writes,
		`POST /groups {"enabled":true,"name":"kids"}`,
		`POST /clients {"client":"10.0.0.1","groups":[0,10]}`,
		`POST /domains/deny/exact {"date_added":0,"date_modified":0,"domain":"example.com","enabled":true,"groups":[3,10],"id":7,"kind":"exact","type":"deny","unicode":""}`,
		`POST /domains/deny/regex {"date_added":0,"date_modified":0,"domain":"a.com","enabled":true,"groups":[0],"id":9,"kind":"regex","type":"deny","unicode":""}`,
	)
}

func TestImportReplace(t *testing.T) {
	f, o := newFixture()
	if err := runImport(t, f, o, false, true); err != nil {
		t.Fatal(err)
	}
	assertWrites(t, f.writes,
		`PUT /groups/Default {"enabled":true,"name":"Default"}`,
		`POST /groups {"enabled":true,"name":"kids"}`,
		`PUT /groups/iot {"enabled":true,"name":"iot"}`,
		`POST /clients {"client":"10.0.0.1","groups":[0,10]}`,
		`PUT /clients/10.0.0.2 {"groups":[3]}`,
		`POST /domains/deny/exact {"date_added":0,"date_modified":0,"domain":"example.com","enabled":true,"groups":[3,10],"id":7,"kind":"exact","type":"deny","unicode":""}`,
		`PUT /domains/allow/exact/a.com {"enabled":true,"groups":[10],"kind":"exact","type":"allow"}`,
		`POST /domains/deny/regex {"date_added":0,"date_modified":0,"domain":"a.com","enabled":true,"groups":[0],"id":9,"kind":"regex","type":"deny","unicode":""}`,
	)
}

func TestImportDryRun(t *testing.T) {
	f, o := newFixture()
	if err := runImport(t, f, o, true, true); err != nil {
		t.Fatal(err)
	}
	assertWrites(t, f.writes)
}

func TestImportMissingGroupAbortsBeforeClientsAndDomains(t *testing.T) {
	f, o := newFixture()
	// group 42 is neither in file, nor on target
	o.Clients[0].Groups = new([]int{42})
	err := runImport(t, f, o, false, false)
	if err == nil || !strings.Contains(err.Error(), "unknown source group ID 42") {
		t.Fatalf("expected missing group error, got %v", err)
	}
	// groups are imported, but nothing else
	assertWrites(t, f.writes, `POST /groups {"enabled":true,"name":"kids"}`)
}

func TestLoadBackupRoundTrip(t *testing.T) {
	_, o := newFixture()
	var buf bytes.Buffer
	if err := dom.DefaultYamlEncoder(&buf, o); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "export.yaml")
	if err := os.WriteFile(file, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := loadBackup(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Groups) != 3 || len(got.Clients) != 2 || len(got.Domains) != 3 {
		t.Fatalf("unexpected content: %+v", got)
	}
	if !slices.Equal(*got.Clients[0].Groups, []int{1, 0}) || *got.Groups[1].Name != "kids" {
		t.Fatalf("unexpected content: %+v", got)
	}
}
