package traust

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Every call reaches the role that serves it: reads and the POSTs that only read to query,
// every other write to command, orders and preflight to ops, health (served in every
// role) to query. An empty Roles keeps the single-BaseURL behaviour, and each role URL
// keeps its own path prefix.
func TestRolesRouteEachCallToItsServingRole(t *testing.T) {
	repositoryID := uuid.New()
	tests := []struct {
		name       string
		prefix     string // path prefix every role URL carries
		noRoles    bool   // today's behaviour: one BaseURL, no Roles
		call       func(*Client) error
		wantRole   string
		wantMethod string
		wantPath   string // the path the serving role must see, without the prefix
	}{
		{
			name:       "a read goes to the query role",
			call:       func(c *Client) error { _, err := c.ListProducts(context.Background(), nil); return err },
			wantRole:   "query",
			wantMethod: "GET",
			wantPath:   "/v1/products",
		},
		{
			name: "a POST that only reads goes to the query role",
			call: func(c *Client) error {
				_, err := c.QueryDashboard(context.Background(), DashboardQuery{
					Measures: []Measure{}, Subject: SubjectFindings,
				})
				return err
			},
			wantRole:   "query",
			wantMethod: "POST",
			wantPath:   "/v1/dashboards:query",
		},
		{
			name: "a write goes to the command role",
			call: func(c *Client) error {
				_, err := c.RegisterRef(context.Background(), repositoryID, RefRegistration{Sha: "f00d"})
				return err
			},
			wantRole:   "command",
			wantMethod: "POST",
			wantPath:   "/v1/repositories/" + repositoryID.String() + "/refs",
		},
		{
			name: "an orders call goes to the ops role",
			call: func(c *Client) error {
				_, err := c.Submit(context.Background(), SubmitRequest{Order: OrderRequest{Asset: "repository"}})
				return err
			},
			wantRole:   "ops",
			wantMethod: "POST",
			wantPath:   "/v1/orders",
		},
		{
			name:       "health, served in every role, goes to the query role",
			call:       func(c *Client) error { _, err := c.Healthz(context.Background()); return err },
			wantRole:   "query",
			wantMethod: "GET",
			wantPath:   "/v1/healthz",
		},
		{
			name:    "empty Roles keeps every call on BaseURL",
			noRoles: true,
			call: func(c *Client) error {
				_, err := c.Submit(context.Background(), SubmitRequest{Order: OrderRequest{Asset: "repository"}})
				return err
			},
			wantRole:   "query",
			wantMethod: "POST",
			wantPath:   "/v1/orders",
		},
		{
			name:       "a role URL's path prefix is kept",
			prefix:     "/by-role",
			call:       func(c *Client) error { _, err := c.Healthz(context.Background()); return err },
			wantRole:   "query",
			wantMethod: "GET",
			wantPath:   "/v1/healthz",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			served := map[string][]string{}
			roleServer := func(role string) *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					served[role] = append(served[role], r.Method+" "+r.URL.Path)
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte("{}"))
				}))
			}
			query, command, ops := roleServer("query"), roleServer("command"), roleServer("ops")
			defer query.Close()
			defer command.Close()
			defer ops.Close()
			cfg := Config{Tokens: StaticToken("test")}
			if test.noRoles {
				cfg.BaseURL = query.URL
			} else {
				cfg.Roles = map[ServingRole]string{
					ServingRoleQuery:   query.URL + test.prefix,
					ServingRoleCommand: command.URL + test.prefix,
					ServingRoleOps:     ops.URL + test.prefix,
				}
			}
			client, err := NewClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if err := test.call(client); err != nil {
				t.Fatal(err)
			}
			for role, requests := range served {
				if role != test.wantRole && len(requests) > 0 {
					t.Fatalf("the %s role served %v", role, requests)
				}
			}
			want := []string{test.wantMethod + " " + test.prefix + test.wantPath}
			if got := served[test.wantRole]; !equalStrings(got, want) {
				t.Fatalf("the %s role served %v, want %v", test.wantRole, got, want)
			}
		})
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// A Roles map that names the wrong roles, or a role URL BaseURL would refuse too, is a
// constructor error; BaseURL is not required once Roles is set, but the two never sit
// side by side.
func TestNewClientValidatesRoles(t *testing.T) {
	all := map[ServingRole]string{
		ServingRoleQuery:   "http://query.test",
		ServingRoleCommand: "http://command.test",
		ServingRoleOps:     "http://ops.test",
	}
	tests := []struct {
		name    string
		baseURL string
		roles   map[ServingRole]string
		ok      bool
	}{
		{name: "all three roles", roles: all, ok: true},
		{name: "BaseURL beside Roles", baseURL: "http://base.test", roles: all},
		{name: "only two roles", roles: map[ServingRole]string{
			ServingRoleQuery: "http://query.test", ServingRoleCommand: "http://command.test",
		}},
		{name: "a role core does not serve", roles: func() map[ServingRole]string {
			roles := map[ServingRole]string{}
			for role, raw := range all {
				roles[role] = raw
			}
			roles["reports"] = "http://reports.test"
			return roles
		}()},
		{name: "a role URL that is not absolute", roles: map[ServingRole]string{
			ServingRoleQuery: "http://query.test", ServingRoleCommand: "command.test", ServingRoleOps: "http://ops.test",
		}},
		{name: "an empty role URL", roles: map[ServingRole]string{
			ServingRoleQuery: "http://query.test", ServingRoleCommand: "", ServingRoleOps: "http://ops.test",
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewClient(Config{BaseURL: test.baseURL, Roles: test.roles, Tokens: StaticToken("test")})
			if test.ok != (err == nil) {
				t.Fatalf("err %v, want error: %t", err, !test.ok)
			}
		})
	}
}

// A request whose route the generated table doesn't know is refused, never sent to a
// guess: no role URL answers and the request keeps its own URL.
func TestRoleRouterRefusesUnknownRoute(t *testing.T) {
	router, err := newRoleRouter(map[ServingRole]string{
		ServingRoleQuery:   "http://query.test",
		ServingRoleCommand: "http://command.test",
		ServingRoleOps:     "http://ops.test",
	})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ name, method, path string }{
		{name: "a path core does not serve", method: "GET", path: "/v1/nonexistent"},
		{name: "a method the path does not serve", method: "DELETE", path: "/v1/products"},
		{name: "an empty path parameter", method: "GET", path: "/v1/repositories//findings"},
		{name: "a path parameter spanning segments", method: "GET", path: "/v1/repositories/a/b/findings"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req, err := http.NewRequest(test.method, "http://query.test"+test.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			routeErr := router.route(req)
			if routeErr == nil {
				t.Fatalf("%s %s routed to %s", test.method, test.path, req.URL)
			}
			if !strings.Contains(routeErr.Error(), "no serving role") {
				t.Fatalf("error %v, want a no-serving-role refusal", routeErr)
			}
			if req.URL.Host != "query.test" || req.URL.Path != test.path {
				t.Fatalf("request rewritten to %s despite the refusal", req.URL)
			}
		})
	}
}

// The most specific template wins: a literal route beside its {param} sibling (the real
// review-queue pair) resolves to the literal, whatever role each carries, and two equally
// specific matches that disagree on the role are refused instead of guessed.
func TestRouteRoleForPrefersTheMostSpecificTemplate(t *testing.T) {
	tests := []struct {
		name     string
		table    []routeRole
		method   string
		path     string
		wantName string // empty when no single match may serve the path
		wantRole ServingRole
	}{
		{
			name:     "the literal review-queue route beats its {finding_id} sibling",
			table:    routeRoles,
			method:   "GET",
			path:     "/v1/findings/review-queue",
			wantName: "ReviewQueue",
			wantRole: ServingRoleQuery,
		},
		{
			name:     "the {finding_id} sibling still serves any other finding",
			table:    routeRoles,
			method:   "GET",
			path:     "/v1/findings/" + uuid.New().String(),
			wantName: "GetFinding",
			wantRole: ServingRoleQuery,
		},
		{
			name: "a literal route wins even when its {param} sibling serves another role",
			table: []routeRole{
				{Name: "Sibling", Method: "GET", Path: "/v1/things/{id}", Role: ServingRoleQuery},
				{Name: "Literal", Method: "GET", Path: "/v1/things/special", Role: ServingRoleCommand},
			},
			method:   "GET",
			path:     "/v1/things/special",
			wantName: "Literal",
			wantRole: ServingRoleCommand,
		},
		{
			name: "the {param} sibling still serves the rest of its route",
			table: []routeRole{
				{Name: "Sibling", Method: "GET", Path: "/v1/things/{id}", Role: ServingRoleQuery},
				{Name: "Literal", Method: "GET", Path: "/v1/things/special", Role: ServingRoleCommand},
			},
			method:   "GET",
			path:     "/v1/things/other",
			wantName: "Sibling",
			wantRole: ServingRoleQuery,
		},
		{
			name: "equally specific matches that agree on the role are fine",
			table: []routeRole{
				{Name: "First", Method: "GET", Path: "/v1/x/{a}", Role: ServingRoleQuery},
				{Name: "Second", Method: "GET", Path: "/v1/{b}/y", Role: ServingRoleQuery},
			},
			method:   "GET",
			path:     "/v1/x/y",
			wantName: "First",
			wantRole: ServingRoleQuery,
		},
		{
			name: "equally specific matches that disagree on the role are refused",
			table: []routeRole{
				{Name: "First", Method: "GET", Path: "/v1/x/{a}", Role: ServingRoleQuery},
				{Name: "Second", Method: "GET", Path: "/v1/{b}/y", Role: ServingRoleCommand},
			},
			method: "GET",
			path:   "/v1/x/y",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			matched, ok := routeRoleFor(test.table, test.method, test.path)
			if test.wantName == "" {
				if ok {
					t.Fatalf("routed to %s (%s), want a refusal", matched.Name, matched.Role)
				}
				return
			}
			if !ok {
				t.Fatalf("%s %s refused, want %s", test.method, test.path, test.wantName)
			}
			if matched.Name != test.wantName || matched.Role != test.wantRole {
				t.Fatalf("routed to %s (%s), want %s (%s)", matched.Name, matched.Role, test.wantName, test.wantRole)
			}
		})
	}
}

// Every operation the generated client serves carries a serving role in the generated
// table, so no call can leave a client configured with Roles unrouted.
func TestRouteRolesCoverEveryOperation(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "client.gen.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	operations := map[string]bool{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
			continue
		}
		if star, ok := fn.Recv.List[0].Type.(*ast.StarExpr); !ok {
			continue
		} else if id, ok := star.X.(*ast.Ident); !ok || id.Name != "ClientWithResponses" {
			continue
		}
		name, ok := strings.CutSuffix(fn.Name.Name, "WithResponse")
		if !ok || strings.HasSuffix(name, "WithBody") {
			continue
		}
		operations[name] = true
	}
	table := map[string]bool{}
	for _, r := range routeRoles {
		if table[r.Name] {
			t.Errorf("%s appears twice in routeRoles", r.Name)
		}
		table[r.Name] = true
	}
	for name := range operations {
		if !table[name] {
			t.Errorf("%s has no entry in routeRoles", name)
		}
	}
	for name := range table {
		if !operations[name] {
			t.Errorf("routeRoles entry %s is not an operation client.gen.go serves", name)
		}
	}
	if len(operations) == 0 {
		t.Fatal("no operations found in client.gen.go")
	}
}
