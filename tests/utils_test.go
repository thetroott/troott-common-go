package tests

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	commontypes "github.com/thetroott/troott-common-go/types"
	"github.com/thetroott/troott-common-go/utils"
)

func TestCoreUtilities(t *testing.T) {
	if utils.Slugit(commontypes.SlugitDTO{Data: "Gamr Tag Backend"}) != "gamr-tag-backend" {
		t.Fatal("SlugIt did not preserve expected behavior")
	}
	if utils.CharLen("Gamr") != 4 || utils.WordLen("Gamr Tag") != 2 {
		t.Fatal("length helpers returned incorrect values")
	}
	if !utils.StrIncludesES6("gamrtag", "tag") || !utils.ListIncludes([]string{"read", "create"}, []string{"read"}, "some") {
		t.Fatal("inclusion helpers returned incorrect values")
	}
	if utils.LeadingNum(7) != "07" || utils.GetCodeFromName("Call of Duty") != "COD" {
		t.Fatal("string formatting helpers returned incorrect values")
	}
	if !utils.HasSAC("invalid value") || utils.HasSAC("valid_value-1") {
		t.Fatal("special character helper returned incorrect values")
	}
}

func TestDateUtilities(t *testing.T) {
	date := utils.DateToday("2025-01-15T12:30:45Z")
	if date.Year != 2025 || date.Month != 1 || date.Date != 15 || date.MonthName != "january" {
		t.Fatalf("unexpected date conversion: %#v", date)
	}
	if !utils.DateIsEqual("2025-01-15", "2025-01-15T22:00:00Z") {
		t.Fatal("expected dates to be equal")
	}
	if !utils.CompareISODate("2025-01-16T00:00:00Z", "2025-01-15T00:00:00Z", commontypes.DateGreaterThan) {
		t.Fatal("expected first date to be greater")
	}
	weeks := utils.GetWeeksInMonth(2025, 1)
	if len(weeks) != 4 || weeks[3].End != 28 {
		t.Fatalf("unexpected February weeks: %#v", weeks)
	}
	if utils.FirstDayOfMonth("2025-02-14").Date.Day() != 1 || utils.LastDayOfMonth("2025-02-14").Date.Day() != 28 {
		t.Fatal("month boundary helpers returned incorrect values")
	}
}

func TestEncodingAndCollectionUtilities(t *testing.T) {
	encoded := utils.StringToBase64(commontypes.StringToBase64DTO{Type: "buffer", Payload: "Gamr"})
	decoded, err := utils.Base64ToString(commontypes.Base64ToStringDTO{Type: "buffer", Payload: encoded})
	if err != nil || decoded != "Gamr" {
		t.Fatalf("base64 round trip failed: %q, %v", decoded, err)
	}
	if !utils.IsBase64("data:image/png;base64,AAAA") || utils.GetBase64Mime("data:image/png;base64,AAAA") != "image/png" {
		t.Fatal("data URI detection failed")
	}
	rearranged := utils.RearrangeArray(0, 2, []any{"a", "b", "c"})
	if !reflect.DeepEqual(rearranged, []any{"b", "c", "a"}) {
		t.Fatalf("unexpected rearranged array: %#v", rearranged)
	}
	mapped, err := utils.ArrayToObject([]commontypes.ArrayToObjectDTO{{Key: "profile", Type: "object", Value: `{"name":"Gamr"}`}})
	if err != nil || mapped["profile"].(map[string]any)["name"] != "Gamr" {
		t.Fatalf("array conversion failed: %#v, %v", mapped, err)
	}
}

func TestURLToBase64(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "text/plain")
		_, _ = writer.Write([]byte("Gamr"))
	}))
	defer server.Close()
	encoded, err := utils.URLToBase64(server.URL, http.Header{"X-Test": []string{"true"}})
	if err != nil || !strings.HasPrefix(encoded, "data:text/plain;base64,") {
		t.Fatalf("URL conversion failed: %q, %v", encoded, err)
	}
}

func TestSentenceComparison(t *testing.T) {
	result := utils.SentComp(commontypes.SentCompDTO{Text1: "gamr tag", Text2: "tag gamr", Pattern: commontypes.SentcompRandom})
	if result.Score != 100 || result.Likely != "equal" {
		t.Fatalf("unexpected sentence comparison: %#v", result)
	}
}
