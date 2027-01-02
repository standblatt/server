package web

import (
	"context"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/standblatt/server/internal/mail"
	"github.com/standblatt/server/internal/permissions"
	"github.com/standblatt/server/internal/store"
	"golang.org/x/crypto/bcrypt"
)

// init makes password hashes cheap, logins in tests would otherwise take a quarter second each.
func init() { bcryptCost = bcrypt.MinCost }

// TOTPCodeForTest exposes the current code of a secret to the web_test package.
func TOTPCodeForTest(secret string, now time.Time) (string, error) {
	return totpCode(secret, now.Unix()/totpPeriod)
}

// FormRangeForTest returns the range the print form of an entry is printed on.
func (s *Server) FormRangeForTest(ctx context.Context, tenantID, entryID int64) (int64, error) {
	r, err := s.renderForm(ctx, tenantID, entryID)
	return r.rangeID, err
}

// SessionIDForTest exposes the hash under which tokens are stored.
func SessionIDForTest(token string) string { return sessionID(token) }

// OperationForTest is an operation of a club with the permissions it needs.
type OperationForTest struct {
	ID, Method, Path string
	Permissions      []string
}

// ClubOperationsForTest lists every operation under /api/tenants/{tenantId}, sorted by path and method.
func ClubOperationsForTest() []OperationForTest {
	return slices.DeleteFunc(OperationsForTest(), func(op OperationForTest) bool {
		return !strings.HasPrefix(op.Path, "/api/tenants/{tenantId}")
	})
}

// OperationsForTest lists every API operation, sorted by path and method.
func OperationsForTest() []OperationForTest {
	s := &Server{}
	api := humago.New(http.NewServeMux(), s.apiConfig())
	s.registerAPI(api)
	var out []OperationForTest
	for path, item := range api.OpenAPI().Paths {
		for method, op := range map[string]*huma.Operation{"GET": item.Get, "POST": item.Post, "PUT": item.Put, "PATCH": item.Patch, "DELETE": item.Delete} {
			if op != nil {
				out = append(out, OperationForTest{ID: op.OperationID, Method: method, Path: path, Permissions: permissionsOf(op.Metadata)})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Path < out[j].Path || out[i].Path == out[j].Path && out[i].Method < out[j].Method
	})
	return out
}

// HelperMayForTest tells whether a helper role may call an operation.
func HelperMayForTest(role store.HelperRole, op string) bool { return helperOps[role][op] }

// TokenMayForTest tells whether an API token with every scope reaches method and path.
func TokenMayForTest(method, path string) bool {
	return tokenRefusal(method, path, permissions.Scopes()) == ""
}

// ObserveOperationsForTest makes f learn every API call with its status and whether a token made it.
func ObserveOperationsForTest(f func(op string, status int, token bool)) { observeOperation = f }

// AuditedBodiesForTest lists the field names of every JSON request body whose values the audit log takes over.
func AuditedBodiesForTest() map[string][]string {
	s := &Server{}
	api := humago.New(http.NewServeMux(), s.apiConfig())
	s.registerAPI(api)
	out := map[string][]string{}
	seen := map[*huma.Schema]bool{}
	var walk func(op string, v *huma.Schema)
	walk = func(op string, v *huma.Schema) {
		if v != nil && v.Ref != "" {
			v = api.OpenAPI().Components.Schemas.SchemaFromRef(v.Ref)
		}
		if v == nil || seen[v] {
			return
		}
		seen[v] = true
		for name, p := range v.Properties {
			out[op] = append(out[op], name)
			walk(op, p)
		}
		walk(op, v.Items)
	}
	for _, item := range api.OpenAPI().Paths {
		for _, op := range []*huma.Operation{item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil || !auditsBody(op) || op.RequestBody == nil || op.RequestBody.Content["application/json"] == nil {
				continue
			}
			clear(seen)
			walk(op.OperationID, op.RequestBody.Content["application/json"].Schema)
		}
	}
	return out
}

// ReferencesForTest lists the IDs an operation takes outside its path as "operation field", from query parameters and
// JSON bodies, such as "create-registration programmes.programmeId".
func ReferencesForTest() []string {
	s := &Server{}
	api := humago.New(http.NewServeMux(), s.apiConfig())
	s.registerAPI(api)
	isID := func(name string) bool {
		return strings.HasSuffix(name, "Id") || strings.HasSuffix(name, "Ids") ||
			slices.Contains([]string{"image", "layout", "programme", "classification"}, name)
	}
	var out []string
	var walk func(op, prefix string, v *huma.Schema)
	walk = func(op, prefix string, v *huma.Schema) {
		if v != nil && v.Ref != "" {
			v = api.OpenAPI().Components.Schemas.SchemaFromRef(v.Ref)
		}
		if v == nil {
			return
		}
		for name, p := range v.Properties {
			if isID(name) && p.Type != "object" && p.Ref == "" {
				out = append(out, op+" "+prefix+name)
			}
			walk(op, prefix+name+".", p)
		}
		walk(op, prefix, v.Items)
	}
	for path, item := range api.OpenAPI().Paths {
		if !strings.HasPrefix(path, "/api/tenants/{tenantId}") {
			continue
		}
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil {
				continue
			}
			for _, p := range op.Parameters {
				if p.In == "query" && isID(p.Name) {
					out = append(out, op.OperationID+" "+p.Name)
				}
			}
			if op.RequestBody != nil {
				for _, c := range op.RequestBody.Content {
					walk(op.OperationID, "", c.Schema)
				}
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// MailForTest queues a mail like the handlers do.
func MailForTest(s *Server, ctx context.Context, m mail.Message) error { return s.mail(ctx, m) }

// UndeclaredForTest serves two operations behind the permission gate, one of a club without declared permissions and
// one without a club, and tells whether a handler was reached.
func UndeclaredForTest(st *store.Store) (http.Handler, *bool) {
	s := &Server{Store: st}
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("test", "1"))
	api.UseMiddleware(s.permissionGate(api))
	reached := new(bool)
	for _, path := range []string{"/api/tenants/{tenantId}/undeclared", "/api/open"} {
		huma.Register(api, huma.Operation{OperationID: path, Method: http.MethodGet, Path: path}, func(context.Context, *struct{}) (*struct{}, error) {
			*reached = true
			return nil, nil
		})
	}
	return mux, reached
}

// EntryFormValuesForTest returns the placeholder values of the print form or wreath card of an entry.
func (s *Server) EntryFormValuesForTest(ctx context.Context, tenantID, entryID int64) (map[string]string, error) {
	f, err := s.entryFormValues(ctx, tenantID, entryID)
	return f.values, err
}

// SwissDateSpanForTest exposes the dates of an event on its documents.
func SwissDateSpanForTest(days []string) string { return swissDateSpan(days) }
