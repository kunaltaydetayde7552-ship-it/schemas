package validation

import (
	"path/filepath"
	"reflect"
	"testing"
)

const destinationConnectionSpec = "schemas/constructs/v1beta3/connection/api.yml"

func TestDestinationConnectionExpiresAtContract(t *testing.T) {
	root := repoRootDir(t)
	raw := loadOpenAPIDocument(t, filepath.Join(root, destinationConnectionSpec))
	metadata := mustLookup(t, raw, "components", "schemas", "DestinationConnectionMetadata")
	props := mustLookup(t, metadata, "properties")
	if got := mustLookup(t, props, "expiresAt", "$ref"); got != "#/components/schemas/DestinationConnectionExpiresAt" {
		t.Errorf("DestinationConnectionMetadata.expiresAt $ref = %v, want shared component", got)
	}
	shared := mustLookup(t, raw, "components", "schemas", "DestinationConnectionExpiresAt")
	if got := mustValue(shared, "type"); got != "string" {
		t.Errorf("DestinationConnectionExpiresAt.type = %v, want string", got)
	}
	if got := mustValue(shared, "format"); got != "date-time" {
		t.Errorf("DestinationConnectionExpiresAt.format = %v, want date-time", got)
	}

	doc := loadSpec(t, destinationConnectionSpec)
	checkCases(t, schemaOf(t, doc, "DestinationConnectionMetadata"), nil, []struct {
		name    string
		body    map[string]any
		wantErr bool
	}{
		{"valid RFC3339 expiry", map[string]any{"expiresAt": "2027-02-17T00:00:00Z"}, false},
		{"expiry may be absent", map[string]any{}, false},
		{"invalid date-time is rejected", map[string]any{"expiresAt": "tomorrow"}, true},
	})

	blowhornRaw := loadOpenAPIDocument(t, filepath.Join(root, "schemas/constructs/v1beta3/blowhorn_desktop/api.yml"))
	accountMetadata := mustLookup(t, blowhornRaw, "components", "schemas", "BlowhornDesktopAccountMetadata", "properties")
	if got := mustLookup(t, accountMetadata, "expiresAt", "$ref"); got != "../connection/api.yml#/components/schemas/DestinationConnectionExpiresAt" {
		t.Errorf("BlowhornDesktopAccountMetadata.expiresAt $ref = %v, want shared component", got)
	}
	if got, want := sortedMappingKeys(accountMetadata), []string{"expiresAt", "url", "userId"}; !reflect.DeepEqual(got, want) {
		t.Errorf("BlowhornDesktopAccountMetadata keys = %v, want %v", got, want)
	}
}
