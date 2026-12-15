package tools

import (
	"strings"
	"testing"

	"github.com/iksnerd/adb-mcp/internal/uiauto"
)

const bareRowHierarchy = `<hierarchy>
<node text="" content-desc="" resource-id="" class="android.view.ViewGroup" clickable="false" focused="false" bounds="[0,0][1080,2400]">
<node text="Hello" content-desc="" resource-id="" class="android.widget.TextView" clickable="false" focused="false" bounds="[0,100][1080,200]"/>
<node text="" content-desc="" resource-id="" class="android.view.View" clickable="true" focused="false" bounds="[0,300][1080,400]"/>
<node text="" content-desc="" resource-id="" class="android.widget.EditText" clickable="false" focused="true" bounds="[0,500][1080,600]"/>
</node>
</hierarchy>`

func TestDropBareRows(t *testing.T) {
	elems, _, err := uiauto.ParseHierarchyFiltered(bareRowHierarchy, uiauto.FilterAll)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		compact  bool
		wantRows int
		wantBare bool
	}{
		{"non-compact keeps the bare wrapper row", false, 4, true},
		{"compact drops the bare wrapper row, keeps text, clickable and focused rows", true, 3, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			shown := elems
			if tc.compact {
				shown = dropBareRows(elems)
			}
			if len(shown) != tc.wantRows {
				t.Fatalf("got %d rows, want %d", len(shown), tc.wantRows)
			}
			hasBare := strings.Contains(compactUI(shown), "(540,1200) [0,0][1080,2400]\n")
			if hasBare != tc.wantBare {
				t.Errorf("bare wrapper row present = %v, want %v", hasBare, tc.wantBare)
			}
		})
	}
}
