package architecture

import (
	"fmt"
	"strings"
	"testing"
)

// aggregateSections are the sections every document of a domain has, in this order.
var aggregateSections = []string{"Concept", "Language", "Invariants", "Operations", "Policies", "References"}

// GOARCH-57, the part a check can decide: each domain folder has its document <noun>.md, titled # <Noun> and with
// every section once, in order; a heading inside a fenced code block is not a section. That it says what the code
// does is GOARCH-58.
func TestGOARCH57(t *testing.T) {
	checkRule(t, checkAggregateDocument,
		"internal/app/cart: domain cart has no document cart.md",
		"internal/app/order/order.md: does not start with # Order",
		"internal/app/order/order.md: no section ## References",
		"internal/app/order/order.md: section ## Invariants out of order",
		"internal/app/order/order.md: section ## Policies appears twice")
	checkAccepts(t, checkAggregateDocument, "internal/app/stock")
}

func checkAggregateDocument(m *module) []string {
	docs := map[string]*mdFile{}
	for _, d := range m.docs {
		docs[d.dir+"/"+d.name] = d
	}
	var out []string
	for _, dir := range m.dirs {
		at := placeOf(dir)
		if at.level != levelDomain {
			continue
		}
		d := docs[dir+"/"+at.noun+".md"]
		if d == nil {
			out = append(out, fmt.Sprintf("%s: domain %s has no document %s.md", dir, at.noun, at.noun))
			continue
		}
		title := "# " + strings.ToUpper(at.noun[:1]) + at.noun[1:]
		out = append(out, checkSections(d, title, aggregateSections)...)
	}
	return out
}
