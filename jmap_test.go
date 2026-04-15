package jmap

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestIDValid(t *testing.T) {
	tests := []struct {
		name    string
		id      ID
		valid   bool
		wantErr string
	}{
		{"valid simple", ID("abc123"), true, ""},
		{"valid with hyphens", ID("a-b-c"), true, ""},
		{"valid with underscores", ID("a_b_c"), true, ""},
		{"valid mixed", ID("Abc-123_XYZ"), true, ""},
		{"valid single char", ID("a"), true, ""},
		{"valid 255 chars", ID(strings.Repeat("a", 255)), true, ""},
		{"empty", ID(""), false, "too short"},
		{"too long", ID(strings.Repeat("a", 256)), false, "too long"},
		{"invalid space", ID("abc def"), false, "invalid characters"},
		{"invalid dot", ID("abc.def"), false, "invalid characters"},
		{"invalid at", ID("abc@def"), false, "invalid characters"},
		{"invalid slash", ID("abc/def"), false, "invalid characters"},
		{"invalid unicode", ID("abc\u00e9"), false, "invalid characters"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := tt.id.Valid()
			if ok != tt.valid {
				t.Errorf("ID(%q).Valid() = %v, want %v", tt.id, ok, tt.valid)
			}
			if tt.valid && err != nil {
				t.Errorf("ID(%q).Valid() unexpected error: %v", tt.id, err)
			}
			if !tt.valid {
				if err == nil {
					t.Errorf("ID(%q).Valid() expected error containing %q", tt.id, tt.wantErr)
				} else if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("ID(%q).Valid() error = %q, want containing %q", tt.id, err.Error(), tt.wantErr)
				}
			}
		})
	}
}

func TestIDMarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		id      ID
		want    string
		wantErr bool
	}{
		{"valid", ID("abc123"), `"abc123"`, false},
		{"empty fails", ID(""), "", true},
		{"invalid chars fails", ID("abc.def"), "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.id)
			if tt.wantErr {
				if err == nil {
					t.Errorf("json.Marshal(ID(%q)) expected error", tt.id)
				}
				return
			}
			if err != nil {
				t.Errorf("json.Marshal(ID(%q)) unexpected error: %v", tt.id, err)
				return
			}
			if string(data) != tt.want {
				t.Errorf("json.Marshal(ID(%q)) = %s, want %s", tt.id, data, tt.want)
			}
		})
	}
}

func TestOperatorConstants(t *testing.T) {
	if OperatorAND != "AND" {
		t.Errorf("OperatorAND = %q, want %q", OperatorAND, "AND")
	}
	if OperatorOR != "OR" {
		t.Errorf("OperatorOR = %q, want %q", OperatorOR, "OR")
	}
	if OperatorNOT != "NOT" {
		t.Errorf("OperatorNOT = %q, want %q", OperatorNOT, "NOT")
	}
}

func TestCollationAlgoConstants(t *testing.T) {
	if ASCIINumeric != "i;ascii-numeric" {
		t.Errorf("ASCIINumeric = %q", ASCIINumeric)
	}
	if ASCIICasemap != "i;ascii-casemap" {
		t.Errorf("ASCIICasemap = %q", ASCIICasemap)
	}
	if UnicodeCasemap != "i;unicode-casemap" {
		t.Errorf("UnicodeCasemap = %q", UnicodeCasemap)
	}
}

func TestAddedItemJSON(t *testing.T) {
	item := AddedItem{ID: ID("item1"), Index: 42}
	data, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded AddedItem
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if decoded.ID != "item1" || decoded.Index != 42 {
		t.Errorf("round-trip failed: %+v", decoded)
	}
}

func TestResultReferenceJSON(t *testing.T) {
	ref := ResultReference{
		ResultOf: "0",
		Name:     "Email/get",
		Path:     "/list/*/id",
	}
	data, err := json.Marshal(ref)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	expected := `{"resultOf":"0","name":"Email/get","path":"/list/*/id"}`
	if string(data) != expected {
		t.Errorf("Marshal = %s, want %s", data, expected)
	}
}

func TestUploadResponseJSON(t *testing.T) {
	jsonStr := `{"accountId":"acc1","blobId":"blob1","type":"text/plain","size":1024}`
	var resp UploadResponse
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if resp.AccountID != "acc1" {
		t.Errorf("AccountID = %q, want %q", resp.AccountID, "acc1")
	}
	if resp.BlobID != "blob1" {
		t.Errorf("BlobID = %q, want %q", resp.BlobID, "blob1")
	}
	if resp.Type != "text/plain" {
		t.Errorf("Type = %q, want %q", resp.Type, "text/plain")
	}
	if resp.Size != 1024 {
		t.Errorf("Size = %d, want %d", resp.Size, 1024)
	}
}
