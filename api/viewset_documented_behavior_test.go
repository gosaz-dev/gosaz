package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/api/parsers"
	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/api/renderers"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
)

func TestRequestHeadersSelectParserAndRenderer(t *testing.T) {
	n := NewContentNegotiator([]renderers.Renderer{renderers.NewJSONRenderer(), renderers.NewCSVRenderer()}, []parsers.Parser{parsers.NewJSONParser(), parsers.NewFormParser()})
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Header.Set("Accept", "text/csv")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if n.SelectRenderer(r).MediaType() != "text/csv" || n.SelectParser(r).MediaType() != "application/x-www-form-urlencoded" {
		t.Fatal("headers did not select the requested formats")
	}
}

func newDocumentedItemsRouter(items []listPaginationTestItem) (*gosazhttp.Router, *spyPaginatedManager) {
	mgr := &spyPaginatedManager{items: items}
	vs := NewBaseViewSet(newListPaginationSerializer, mgr, &listPaginationTestItem{})
	router := NewRouter("/api")
	router.Register("items", vs)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)
	return handler, mgr
}

func TestListPagination_PageNumberLimitOffsetAndUnsupportedCursor(t *testing.T) {
	handler, mgr := newDocumentedItemsRouter([]listPaginationTestItem{{ID: 1, Name: "one"}, {ID: 2, Name: "two"}, {ID: 3, Name: "three"}})

	r := httptest.NewRequest(http.MethodGet, "/api/items/?page=2&page_size=1", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK || mgr.receivedOffset != 1 || mgr.receivedLimit != 1 {
		t.Fatalf("page_number status=%d offset=%d limit=%d body=%s", w.Code, mgr.receivedOffset, mgr.receivedLimit, w.Body.String())
	}

	rLO := httptest.NewRequest(http.MethodGet, "/api/items/?limit=2&offset=1", nil)
	wLO := httptest.NewRecorder()
	handler.ServeHTTP(wLO, rLO)
	if wLO.Code != http.StatusOK || mgr.receivedOffset != 1 || mgr.receivedLimit != 2 {
		t.Fatalf("limit_offset status=%d offset=%d limit=%d body=%s", wLO.Code, mgr.receivedOffset, mgr.receivedLimit, wLO.Body.String())
	}

	rCur := httptest.NewRequest(http.MethodGet, "/api/items/?cursor=opaque", nil)
	wCur := httptest.NewRecorder()
	handler.ServeHTTP(wCur, rCur)
	if wCur.Code != http.StatusBadRequest {
		t.Fatalf("cursor expected 400, got status=%d body=%s", wCur.Code, wCur.Body.String())
	}
}

func TestListPastEndPageReturnsEmptyResults(t *testing.T) {
	handler, _ := newDocumentedItemsRouter([]listPaginationTestItem{{ID: 1, Name: "one"}})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/items/?page=5&page_size=1", nil))
	var body struct {
		Count   int           `json:"count"`
		Results []interface{} `json:"results"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || body.Count != 1 || len(body.Results) != 0 {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestDestroyDeletesRecord(t *testing.T) {
	manager, handler := setupAPISQLiteViewSet(t)
	item := &apiSQLiteModel{Email: "delete@example.test"}
	if err := manager.Create(context.Background(), item); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/items/1", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	count, err := manager.Count(context.Background())
	if err != nil || count != 0 {
		t.Fatalf("count=%d err=%v", count, err)
	}
}

type denyDocumentedAction struct{}

func (denyDocumentedAction) HasPermission(*http.Request, permissions.ViewSet) bool { return false }
func (denyDocumentedAction) HasObjectPermission(*http.Request, permissions.ViewSet, interface{}) bool {
	return false
}
func (denyDocumentedAction) GetMessage() string { return "denied" }
func (denyDocumentedAction) GetCode() string    { return "denied" }

func TestCustomActionEnforcesViewSetAccessChecks(t *testing.T) {
	router := NewRouter("/api")
	vs := createRouterTestViewSet()
	vs.Permissions = []permissions.Permission{denyDocumentedAction{}}
	router.Register("items", vs)
	router.Action("items", "ping", ActionConfig{}, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	router.Action("items", "public_ping", ActionConfig{SkipAuth: true}, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)
	custom := httptest.NewRecorder()
	handler.ServeHTTP(custom, httptest.NewRequest(http.MethodGet, "/api/items/ping", nil))
	publicCustom := httptest.NewRecorder()
	handler.ServeHTTP(publicCustom, httptest.NewRequest(http.MethodGet, "/api/items/public_ping", nil))
	standard := httptest.NewRecorder()
	handler.ServeHTTP(standard, httptest.NewRequest(http.MethodGet, "/api/items/", nil))
	if custom.Code != http.StatusForbidden || publicCustom.Code != http.StatusAccepted || standard.Code != http.StatusForbidden {
		t.Fatalf("custom=%d publicCustom=%d standard=%d", custom.Code, publicCustom.Code, standard.Code)
	}
}

func TestConfigurationErrorNamesOperationsWithoutConfiguredValues(t *testing.T) {
	qs := &checkReadQueryset{DSN: checkSecretDSN}
	err := newCheckViewSet(qs).CheckConfiguration()
	if err == nil || !strings.Contains(err.Error(), "Create") || strings.Contains(err.Error(), checkSecretDSN) {
		t.Fatalf("error=%v", err)
	}
}

type computedTestSerializer struct{ *BaseSerializer }

func (s *computedTestSerializer) ToJSON() ([]byte, error) {
	return []byte(`{"id":42,"computed":"from serializer"}`), nil
}
func (s *computedTestSerializer) Fields() []string { return []string{"id", "computed"} }

func TestBaseViewSetResponsesContainOnlyModelFields(t *testing.T) {
	vs := NewBaseViewSet(func() Serializer { return &computedTestSerializer{NewBaseSerializer(nil)} }, &routerTestQueryset{items: []*routerTestModel{{ID: 42}}}, &routerTestModel{})
	router := NewRouter("/api")
	router.Register("items", vs)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/items/42", nil))
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || body["id"] != float64(42) {
		t.Fatalf("status=%d body=%v", w.Code, body)
	}
	if _, ok := body["computed"]; ok {
		t.Fatalf("computed serializer value leaked into response: %v", body)
	}
}
