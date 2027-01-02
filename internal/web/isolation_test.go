package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/standblatt/server/internal/mail"
	"github.com/standblatt/server/internal/store"
	"github.com/standblatt/server/internal/web"
)

// obj is a JSON object of a request.
type obj = map[string]any

// file is a multipart body: the content of the field "file" and further fields.
type file struct {
	content []byte
	fields  map[string]string
}

// isolationClub is a club that has one of everything; ids holds them under the names of the path parameters.
type isolationClub struct {
	admin *http.Client
	name  string
	ids   map[string]int64
}

// send makes a request with a JSON or multipart body.
func (e *env) send(c *http.Client, method, path string, body any) (int, []byte) {
	e.t.Helper()
	f, ok := body.(file)
	if !ok {
		return e.do(c, method, path, body)
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile("file", "upload")
	part.Write(f.content)
	for k, v := range f.fields {
		w.WriteField(k, v)
	}
	w.Close()
	req, _ := http.NewRequest(method, e.srv.URL+path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

// testPNG returns a small image.
func testPNG() []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 20, 28)))
	return b.Bytes()
}

// isolationProgramme is a programme with an award everybody reaches.
func isolationProgramme(name string, attempts int) obj {
	return obj{"name": name, "attempts": attempts, "showOnRankings": true, "series": []obj{{"shots": 10, "maxPoints": 100}},
		"prices": []obj{{"ageCategory": "elite", "price": 10}},
		"awards": []obj{{"name": "Wreath", "kind": "card", "value": 8, "limits": []obj{{"ageCategory": "elite", "points": 10}}}}}
}

// isolationLayout is a print form for registrations or, by default, results that shows an image.
func isolationLayout(name, source string, image int64) obj {
	return obj{"name": name, "source": source, "width": 100, "height": 50, "elements": []obj{{"type": "image", "x": 1, "y": 1, "w": 10, "h": 10, "image": image}}}
}

// isolationClassification is a classification over one programme.
func isolationClassification(name string, programme int64) obj {
	return obj{"name": name, "parts": []obj{{"programmeId": programme, "count": 1}}, "classes": []obj{}, "tieBreak": []string{"series"}}
}

// isolationEvent is an event with every module on.
func (e *env) isolationEvent(c *http.Client, name string, ranges ...int64) obj {
	e.t.Helper()
	code, b := e.do(c, "GET", "/api/modules", nil)
	expect(e.t, "modules", code, 200, b)
	var list []struct{ Key, Level string }
	json.Unmarshal(b, &list)
	keys := []string{}
	for _, m := range list {
		if m.Level == "event" {
			keys = append(keys, m.Key)
		}
	}
	return obj{"name": name, "startsOn": time.Now().AddDate(0, 2, 0).Format(time.DateOnly), "rangeIds": ranges, "modules": keys}
}

// isolationClub creates a club with one of everything through the API; its name is part of every other name.
func (e *env) isolationClub(name string) isolationClub {
	e.t.Helper()
	t := e.t
	tid := e.tenant(name)
	user := strings.ToLower(name)
	e.user(user, tid, store.RoleAdmin)
	c := isolationClub{admin: e.login(user), name: name, ids: map[string]int64{"tenantId": tid}}
	ids := c.ids
	call := func(client *http.Client, method, path string, body any) []byte {
		t.Helper()
		code, b := e.send(client, method, path, body)
		if code >= 300 {
			t.Fatalf("%s %s: %d %s", method, path, code, b)
		}
		return b
	}
	url := func(format string, args ...any) string {
		return fmt.Sprintf("/api/tenants/%d", tid) + fmt.Sprintf(format, args...)
	}
	// add creates something and remembers its ID, from the answer or the last one of the list.
	add := func(key, path string, body any) int64 {
		t.Helper()
		var one struct{ ID int64 }
		if json.Unmarshal(call(c.admin, "POST", path, body), &one); one.ID == 0 {
			var list []struct{ ID int64 }
			if json.Unmarshal(call(c.admin, "GET", path, nil), &list); len(list) == 0 {
				t.Fatalf("no ID for %s", key)
			}
			one.ID = list[len(list)-1].ID
		}
		ids[key] = one.ID
		return one.ID
	}

	rng := add("rangeId", url("/ranges"), obj{"name": name + " range", "laneCount": 10})
	add("agentId", url("/ranges/%d/print-agents", rng), obj{"name": name + " agent"})
	club := add("clubId", url("/clubs"), obj{"name": name + " guests"})
	add("shooterId", url("/shooters"), obj{"firstname": name, "lastname": "Shooter", "birthday": "1990-01-01", "clubIds": []int64{club}})
	add("roleId", url("/roles"), obj{"name": name + " role", "permissions": []string{"events.view"}})
	ids["userId"] = e.user(user+"-member", tid, store.RoleStaff)
	add("invitationId", url("/invitations"), obj{"emails": []string{user + "@example.org"}, "roleId": ids["roleId"]})
	img := add("imageId", url("/images"), file{testPNG(), map[string]string{"name": name + " logo"}})
	ids["resultsLayout"] = add("layoutId", url("/layouts"), isolationLayout(name+" card", "results", img))
	ids["rankLayout"] = add("layoutId", url("/layouts"), isolationLayout(name+" certificate", "rank", img))
	add("layoutId", url("/layouts"), isolationLayout(name+" strip", "registration", img))
	call(c.admin, "PUT", url("/layouts/%d/background", ids["layoutId"]), file{content: testPNG()})

	ev := add("eventId", url("/events"), e.isolationEvent(c.admin, name+" event", rng))
	ids["otherProgramme"] = add("programmeId", url("/events/%d/programmes", ev), isolationProgramme(name+" second", 20))
	prog := add("programmeId", url("/events/%d/programmes", ev), isolationProgramme(name+" programme", 20))
	ids["single"] = add("programmeId", url("/events/%d/programmes", ev), isolationProgramme(name+" single", 1))
	ids["otherSingle"] = add("programmeId", url("/events/%d/programmes", ev), isolationProgramme(name+" other single", 1))
	ids["programmeId"] = prog
	call(c.admin, "PUT", url("/programmes/%d/form", prog), obj{"layoutId": ids["resultsLayout"]})
	add("classificationId", url("/events/%d/classifications", ev), isolationClassification(name+" classification", prog))
	add("codeId", url("/events/%d/helper-codes", ev), obj{"name": name + " helper", "role": "results"})
	add("tokenId", url("/events/%d/kiosk-tokens", ev), obj{"name": name + " screen"})

	reg := add("registrationId", url("/events/%d/registrations", ev), obj{"shooterId": ids["shooterId"], "programmes": []obj{{"programmeId": prog}}})
	var sheet web.ResultSheet
	json.Unmarshal(call(c.admin, "GET", url("/registrations/%d/results", reg), nil), &sheet)
	ids["entryId"] = sheet.Entries[0].EntryID
	call(c.admin, "PUT", url("/entries/%d/results", ids["entryId"]), obj{"series": []obj{{"points": 90}}})
	json.Unmarshal(call(c.admin, "GET", url("/registrations/%d/results", reg), nil), &sheet)
	ids["tierId"] = sheet.Entries[0].EligibleAwards[0].ID

	starts := time.Now().AddDate(0, 1, 0)
	add("reservationId", url("/ranges/%d/reservations", rng), isolationReservation(name+" reservation", starts))
	call(c.admin, "PUT", url("/events/%d/booking", ev), obj{"from": "08:00", "to": "10:00", "slotMinutes": 60})
	var cfg web.BookingConfig
	json.Unmarshal(call(c.admin, "POST", url("/events/%d/booking/code", ev), nil), &cfg)
	call(e.client(), "POST", "/api/booking/"+cfg.Code+"/requests", obj{"club": name + " guests", "contact": "Ida", "email": "ida@example.org",
		"items":    []obj{{"rangeId": rng, "start": cfg.Slots[0].Start, "end": cfg.Slots[0].End, "lanes": 1}},
		"shooters": []obj{{"firstname": name, "lastname": "Guest", "birthday": "1991-01-01"}}})
	var requests []struct{ ID int64 }
	json.Unmarshal(call(c.admin, "GET", url("/events/%d/booking-requests", ev), nil), &requests)
	ids["requestId"] = requests[0].ID
	return c
}

// isolationReservation is a reservation of two lanes for an hour.
func isolationReservation(description string, starts time.Time) obj {
	return obj{"description": description, "lanes": "1-2", "startsAt": starts.Format(time.RFC3339), "endsAt": starts.Add(time.Hour).Format(time.RFC3339)}
}

// dbState returns a hash per table, without the tables every request may write to.
func dbState(t *testing.T, conn *pgx.Conn) map[string]string {
	t.Helper()
	ctx := context.Background()
	rows, err := conn.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public'
		AND tablename NOT IN ('sessions', 'rate_limits', 'api_tokens', 'settings', 'mails') AND tablename NOT LIKE '%audit%' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	var q []string
	for _, n := range tables {
		q = append(q, fmt.Sprintf(`SELECT '%s', coalesce(md5(string_agg(x::text, '|' ORDER BY x::text)), '') FROM %s x`, n, pgx.Identifier{n}.Sanitize()))
	}
	rows, err = conn.Query(ctx, strings.Join(q, " UNION ALL "))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	var name, hash string
	if _, err := pgx.ForEachRow(rows, []any{&name, &hash}, func() error { out[name] = hash; return nil }); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestClubIsolation has the admin of one club call every operation in their own club with the IDs of another club: in
// path, query and body such an ID must be refused or answered like one that does not exist, and nothing may be written.
// A new operation or a new ID in a body fails the test until it has a case here.
func TestClubIsolation(t *testing.T) {
	t.Parallel()
	e := newEnvWith(t, func(s *web.Server) {
		s.Signup = true
		s.SendMail = func(context.Context, mail.Message) error { return nil }
	})
	victim, own := e.isolationClub("Victim"), e.isolationClub("Mallory")
	conn, err := pgx.Connect(context.Background(), e.st.ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	var pairing struct{ Code string }
	code, b := e.do(e.client(), "POST", "/api/agent/pair", obj{"name": "PC", "os": "linux", "version": "v1"})
	expect(t, "pair", code, 201, b)
	json.Unmarshal(b, &pairing)

	const nobody = 999999 // an ID that exists nowhere
	o, v := own.ids, victim.ids
	starts := time.Now().AddDate(0, 1, 7)
	series := []obj{{"points": 50}}
	layout := func(id int64) obj { return isolationLayout("Changed", "results", id) }
	event := func(change func(obj)) obj {
		ev := e.isolationEvent(own.admin, "Changed", o["rangeId"])
		change(ev)
		return ev
	}
	// bodies are valid in the own club, so only the foreign ID in the path can be the reason for a refusal
	bodies := map[string]any{
		"update-booking-shooters":     obj{"shooters": []obj{{"firstname": "A", "lastname": "B"}}},
		"update-club":                 obj{"name": "Changed"},
		"merge-club":                  obj{"intoId": o["clubId"]},
		"set-award":                   obj{"tierId": nil},
		"save-results":                obj{"series": series},
		"update-event":                event(func(obj) {}),
		"archive-event":               obj{"archived": true},
		"set-booking-settings":        obj{"from": "08:00", "to": "10:00", "slotMinutes": 60},
		"create-classification":       isolationClassification("New", o["programmeId"]),
		"update-classification":       isolationClassification("Changed", o["programmeId"]),
		"copy-event":                  obj{"name": "Copy", "startsOn": "2030-01-01"},
		"create-helper-code":          obj{"name": "New", "role": "results"},
		"create-kiosk-token":          obj{"name": "New"},
		"create-programme":            isolationProgramme("New", 20),
		"copy-programmes":             obj{"fromEventId": o["eventId"]},
		"import-programme":            obj{"format": "standblatt.programme", "version": 1, "programme": isolationProgramme("New", 20)},
		"set-public-ranking-settings": obj{"url": "https://example.org"},
		"create-registration":         obj{"shooterId": o["shooterId"], "programmes": []obj{{"programmeId": o["programmeId"]}}},
		"enter-result":                obj{"shooterId": o["shooterId"], "programmeId": o["programmeId"], "series": series},
		"import-results":              file{content: []byte("firstname;lastname;birthday;programme;s1\nMallory;Shooter;1990-01-01;Mallory programme;50\n")},
		"update-layout":               layout(o["imageId"]),
		"set-layout-background":       file{content: testPNG()},
		"update-programme":            isolationProgramme("Changed", 20),
		"set-programme-active":        obj{"active": false},
		"set-programme-combination":   obj{"combinableWithId": nil},
		"set-programme-form":          obj{"layoutId": nil},
		"set-programme-range":         obj{"rangeId": nil},
		"set-special-prizes":          obj{"ranks": 1, "minCategory": 1, "minClub": 0},
		"update-range":                obj{"name": "Changed", "laneCount": 5},
		"create-print-agent":          obj{"name": "New"},
		"pair-print-agent":            obj{"name": "New", "code": pairing.Code},
		"set-print-setting":           obj{"document": "lane_sheet", "printer": "x", "options": obj{}},
		"print-test-page":             obj{"printer": "x", "options": obj{}},
		"create-reservation":          isolationReservation("New", starts),
		"update-registration":         obj{"programmes": []obj{{"programmeId": o["programmeId"]}}},
		"update-reservation":          isolationReservation("Changed", starts),
		"update-role":                 obj{"name": "Changed", "permissions": []string{"events.view"}},
		"update-shooter":              obj{"firstname": "Changed", "lastname": "Changed"},
		"add-shooter-club":            obj{"clubId": o["clubId"]},
		"set-user-role":               obj{"roleId": o["roleId"]},
	}
	queries := map[string]string{"certificates": fmt.Sprintf("?layout=%d&programme=%d", o["rankLayout"], o["programmeId"])}
	// refused answer 422 because the programme of the own club is not one of the other event
	refused := []string{"create-classification", "update-classification"}
	var templates []struct{ ID int64 }
	code, b = e.do(own.admin, "GET", "/api/programme-templates", nil)
	expect(t, "templates", code, 200, b)
	if json.Unmarshal(b, &templates); len(templates) > 0 {
		bodies["programme-from-template"] = obj{"templateId": templates[0].ID}
	} else {
		bodies["programme-from-template"] = obj{"templateId": 1}
	}

	state := dbState(t, conn)
	// unchanged reports the tables a refused call wrote to.
	unchanged := func(what string) {
		t.Helper()
		now := dbState(t, conn)
		for name, hash := range now {
			if state[name] != hash {
				t.Errorf("%s changed the table %s", what, name)
			}
		}
		state = now
	}
	fill := func(path string, ids map[string]int64) string {
		return pathParam.ReplaceAllStringFunc(path, func(p string) string {
			switch key := strings.Trim(p, "{}"); key {
			case "document":
				return "result_sheet"
			case "report":
				return "revenue"
			default:
				if ids[key] == 0 {
					t.Fatalf("%s: isolationClub has no %s", path, key)
				}
				return fmt.Sprint(ids[key])
			}
		})
	}
	byID := map[string]web.OperationForTest{}
	for _, op := range web.ClubOperationsForTest() {
		byID[op.ID] = op
		for _, m := range pathParam.FindAllStringSubmatch(op.Path, -1) {
			if m[1] == "tenantId" || v[m[1]] == 0 && !strings.HasSuffix(m[1], "Id") {
				continue
			}
			call := func(id int64) (int, []byte) {
				ids := maps.Clone(o)
				ids[m[1]] = id
				return e.send(own.admin, op.Method, fill(op.Path, ids)+queries[op.ID], bodies[op.ID])
			}
			what := fmt.Sprintf("%s with the %s of another club", op.ID, m[1])
			if code, b := call(v[m[1]]); code != 404 {
				if missing, like := call(nobody); op.Method != "GET" && !slices.Contains(refused, op.ID) || code >= 500 || code != missing || !bytes.Equal(b, like) {
					t.Errorf("%s: %d %.300s (a 422 asks for a valid body in this test)", what, code, b)
				}
			}
			unchanged(what)
			if op.Method == "GET" {
				if code, b := e.do(own.admin, "GET", fill(op.Path, o)+queries[op.ID], nil); code != 200 {
					t.Errorf("%s in the own club: %d %.300s", op.ID, code, b)
				}
			}
		}
		state = dbState(t, conn) // printing a result sheet creates its ranking code
	}

	// with returns the body of an operation with one field replaced.
	with := func(op, field string, value any) obj {
		b := maps.Clone(bodies[op].(obj))
		b[field] = value
		return b
	}
	settings := func(field string) func(int64) any {
		return func(id int64) any { return event(func(ev obj) { ev["settings"] = obj{field: id} }) }
	}
	printing := func(document, field string, more obj) func(int64) any {
		return func(id int64) any {
			b := obj{"document": document, field: id}
			maps.Copy(b, more)
			return b
		}
	}
	// references has a case for each ID outside the path: where it comes from and the body (or query) it is used in
	type reference struct {
		key  string
		body func(id int64) any
	}
	query := func(format string) func(int64) any {
		return func(id int64) any { return fmt.Sprintf(format, id) }
	}
	field := func(op, name string) func(int64) any {
		return func(id int64) any { return with(op, name, id) }
	}
	certificates := fmt.Sprintf("?layout=%d&", o["rankLayout"])
	references := map[string]reference{
		"preview-layout entryId":                     {"entryId", query("?entryId=%d")},
		"certificates layout":                        {"rankLayout", query(fmt.Sprintf("?programme=%d&layout=%%d", o["programmeId"]))},
		"certificates programme":                     {"programmeId", query(certificates + "programme=%d")},
		"certificates classification":                {"classificationId", query(certificates + "classification=%d")},
		"get-classification-rankings classification": {"classificationId", query("?classification=%d")},
		"get-rankings programme":                     {"programmeId", query("?programme=%d")},
		"search-shooters clubId":                     {"clubId", query("?clubId=%d")},
		"create-registration shooterId":              {"shooterId", field("create-registration", "shooterId")},
		"create-registration clubId":                 {"clubId", field("create-registration", "clubId")},
		"create-registration rangeId":                {"rangeId", func(id int64) any { b := with("create-registration", "rangeId", id); b["lane"] = 3; return b }},
		"create-registration programmes.programmeId": {"programmeId", func(id int64) any { return with("create-registration", "programmes", []obj{{"programmeId": id}}) }},
		"enter-result shooterId":                     {"shooterId", field("enter-result", "shooterId")},
		"enter-result programmeId":                   {"otherProgramme", field("enter-result", "programmeId")},
		"enter-result clubId": {"clubId", func(id int64) any {
			b := with("enter-result", "clubId", id) // only a new registration takes the club
			b["programmeId"] = o["single"]
			return b
		}},
		"update-registration rangeId": {"rangeId", func(id int64) any { b := with("update-registration", "rangeId", id); b["lane"] = 4; return b }},
		"update-registration programmes.programmeId": {"otherProgramme", func(id int64) any {
			return with("update-registration", "programmes", []obj{{"programmeId": o["programmeId"]}, {"programmeId": id}})
		}},
		"set-award tierId":                         {"tierId", func(id int64) any { return obj{"tierId": id} }},
		"create-event rangeIds":                    {"rangeId", func(id int64) any { return event(func(ev obj) { ev["rangeIds"] = []int64{id} }) }},
		"create-event settings.controlStripFormId": {"layoutId", settings("controlStripFormId")},
		"create-event settings.laneSheetFormId":    {"layoutId", settings("laneSheetFormId")},
		"create-event settings.resultSheetFormId":  {"layoutId", settings("resultSheetFormId")},
		"create-event settings.wreathCardFormId":   {"resultsLayout", settings("wreathCardFormId")},
		"update-event rangeIds": {"rangeId", func(id int64) any {
			return event(func(ev obj) { ev["rangeIds"] = slices.Compact([]int64{o["rangeId"], id}) })
		}},
		"update-event settings.controlStripFormId": {"layoutId", settings("controlStripFormId")},
		"update-event settings.laneSheetFormId":    {"layoutId", settings("laneSheetFormId")},
		"update-event settings.resultSheetFormId":  {"layoutId", settings("resultSheetFormId")},
		"update-event settings.wreathCardFormId":   {"resultsLayout", settings("wreathCardFormId")},
		"create-classification parts.programmeId":  {"programmeId", func(id int64) any { return isolationClassification("New", id) }},
		"update-classification parts.programmeId":  {"programmeId", func(id int64) any { return isolationClassification("Changed", id) }},
		"create-helper-code rangeId": {"rangeId", func(id int64) any {
			return obj{"name": "New", "role": "scorer", "lanes": "1-2", "rangeId": id}
		}},
		"copy-programmes fromEventId":                {"eventId", field("copy-programmes", "fromEventId")},
		"create-layout elements.image":               {"imageId", func(id int64) any { return isolationLayout("New", "results", id) }},
		"update-layout elements.image":               {"imageId", func(id int64) any { return layout(id) }},
		"set-programme-combination combinableWithId": {"otherSingle", field("set-programme-combination", "combinableWithId")},
		"set-programme-form layoutId":                {"resultsLayout", field("set-programme-form", "layoutId")},
		"set-programme-range rangeId":                {"rangeId", field("set-programme-range", "rangeId")},
		"create-shooter clubIds": {"clubId", func(id int64) any {
			return obj{"firstname": "New", "lastname": "Shooter", "clubIds": []int64{id}}
		}},
		"add-shooter-club clubId":        {"clubId", field("add-shooter-club", "clubId")},
		"merge-club intoId":              {"clubId", field("merge-club", "intoId")},
		"invite-users roleId":            {"roleId", func(id int64) any { return obj{"emails": []string{"new@example.org"}, "roleId": id} }},
		"add-user roleId":                {"roleId", func(id int64) any { return obj{"name": "newuser", "password": "long-enough-1", "roleId": id} }},
		"set-user-role roleId":           {"roleId", func(id int64) any { return obj{"roleId": id} }},
		"confirm-booking-request clubId": {"clubId", func(id int64) any { return obj{"clubId": id} }},
		"adopt-booking-shooters clubId":  {"clubId", func(id int64) any { return obj{"clubId": id} }},
		"print registrationId":           {"registrationId", printing("result_sheet", "registrationId", nil)},
		"print entryId":                  {"entryId", printing("wreath_card", "entryId", nil)},
		"print layoutId":                 {"rankLayout", printing("certificate", "layoutId", obj{"eventId": o["eventId"], "programmeId": o["programmeId"]})},
		"print eventId":                  {"eventId", printing("certificate", "eventId", obj{"layoutId": o["rankLayout"], "programmeId": o["programmeId"]})},
		"print programmeId":              {"programmeId", printing("certificate", "programmeId", obj{"layoutId": o["rankLayout"], "eventId": o["eventId"]})},
		"print classificationId":         {"classificationId", printing("certificate", "classificationId", obj{"layoutId": o["rankLayout"], "eventId": o["eventId"]})},
	}
	// exempt are IDs that do not belong to a club or that the operation ignores
	// (the excluded club is only compared with the clubs of the own registrations)
	exempt := []string{"programme-from-template templateId", "decline-booking-request clubId",
		"create-event settings.excludedClubId", "update-event settings.excludedClubId"}
	for _, name := range web.ReferencesForTest() {
		if _, ok := references[name]; !ok && !slices.Contains(exempt, name) {
			t.Errorf("%s takes an ID without a case in this test", name)
		}
	}
	// shooters are only adopted from a confirmed request
	const confirm = "confirm-booking-request clubId"
	order := slices.DeleteFunc(slices.Sorted(maps.Keys(references)), func(name string) bool { return name == confirm })
	for _, name := range append([]string{confirm}, order...) {
		r := references[name]
		op := byID[strings.Fields(name)[0]]
		call := func(id int64) (int, []byte) {
			ids := maps.Clone(o)
			switch op.ID {
			case "set-programme-combination": // refuses programmes with several attempts
				ids["programmeId"] = o["single"]
			case "preview-layout": // only forms for results show an entry
				ids["layoutId"] = o["resultsLayout"]
			}
			path, body := fill(op.Path, ids), r.body(id)
			if q, ok := body.(string); ok {
				path, body = path+q, nil
			}
			return e.send(own.admin, op.Method, path, body)
		}
		code, b := call(v[r.key])
		if code < 400 {
			if missing, like := call(nobody); missing != code || !bytes.Equal(b, like) {
				t.Errorf("%s of another club: %d %.300s", name, code, b)
			}
		}
		if code >= 500 || strings.Contains(string(b), victim.name) {
			t.Errorf("%s of another club: %d %.300s", name, code, b)
		}
		unchanged(name + " of another club")
		// the same call with the own ID works, so the refusal was about the club
		if code, b := call(o[r.key]); code >= 300 && name != "merge-club intoId" {
			t.Errorf("%s of the own club: %d %.300s", name, code, b)
		}
		state = dbState(t, conn)
	}
	foreign, _ := json.Marshal(map[string]int64{"Unknown club": v["clubId"]})
	csv := []byte("license;firstname;lastname;birthday;club\n200001;New;Import;1990-01-01;Unknown club\n")
	code, b = e.send(own.admin, "POST", fill("/api/tenants/{tenantId}/shooters/import", o), file{csv, map[string]string{"clubs": string(foreign)}})
	if code < 400 || code >= 500 {
		t.Errorf("import into a club of another club: %d %s", code, b)
	}
	unchanged("import into a club of another club")
}

// TestAnonymousAccess calls every operation without a login; only the listed ones may answer anything but 401.
func TestAnonymousAccess(t *testing.T) {
	t.Parallel()
	e := newEnvWith(t, func(s *web.Server) { s.Signup = true })
	c := e.isolationClub("Victim")
	training := obj{"disciplineId": 1, "kind": "training", "series": []obj{{"shots": 10, "total": 90}}, "startedAt": "2026-01-01T10:00:00Z"}
	discipline := obj{"name": "x", "decimal": false, "maxShot": 10, "seriesCount": 1, "shotsPerSeries": 10}
	// bodies are valid where the body is checked before the login, so that only the login can be missing
	bodies := map[string]any{
		"agent-hello":           obj{"os": "linux", "version": "v1", "printers": []obj{}},
		"agent-finish-job":      obj{"ok": true},
		"update-my-booking":     obj{"club": "x", "contact": "x", "email": "x@example.org", "items": []obj{}},
		"set-my-locale":         obj{"locale": "de"},
		"change-password":       obj{"currentPassword": "x", "newPassword": "long-enough-1"},
		"create-api-token":      obj{"name": "x", "scopes": []string{"training:read"}},
		"totp-enable":           obj{"code": "123456", "secret": "ABCDEFGHIJKLMNOP", "password": "x"},
		"totp-disable":          obj{"password": "x"},
		"passkey-options":       obj{"password": "x"},
		"delete-passkey":        obj{"password": "x"},
		"create-passkey":        obj{"name": "x", "credential": obj{}},
		"delete-my-account":     obj{"password": "x"},
		"import-my-competition": obj{"disciplineId": 1},
		"create-my-discipline":  discipline,
		"update-my-discipline":  discipline,
		"set-my-email":          obj{"email": "x@example.org", "password": "x"},
		"set-my-goal":           obj{"targetTotal": 90},
		"set-my-profile":        obj{"firstname": "x", "lastname": "x"},
		"create-my-training":    training,
		"update-my-training":    training,
		"create-my-weapon":      obj{"name": "x"},
		"rename-my-weapon":      obj{"name": "x"},
	}
	public := []string{"list-modules", "login", "logout", "signup", "verify-email", "forgot-password", "reset-password", "get-auth-options", "get-version", "passkey-login-options", "passkey-login",
		"get-booking", "create-booking-request", "get-invitation", "accept-invitation", "public-ranking", "agent-pair", "agent-pair-status"}
	for _, op := range web.OperationsForTest() {
		path := pathParam.ReplaceAllStringFunc(op.Path, func(p string) string {
			if id := c.ids[strings.Trim(p, "{}")]; id != 0 {
				return fmt.Sprint(id)
			}
			return "1"
		})
		body := bodies[op.ID]
		if body == nil && op.Method != "GET" && op.Method != "DELETE" {
			body = obj{}
		}
		code, b := e.do(e.client(), op.Method, path, body)
		if open := slices.Contains(public, op.ID); !open && code != 401 {
			t.Errorf("%s %s (%s) without a login: %d %.200s", op.Method, op.Path, op.ID, code, b)
		} else if open && code == 401 {
			t.Errorf("%s is listed as public but needs a login", op.ID)
		}
		if strings.Contains(string(b), c.name) {
			t.Errorf("%s shows data without a login: %.200s", op.ID, b)
		}
	}
}
