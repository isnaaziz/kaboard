package kafka

import (
	"errors"
	"slices"
	"testing"

	"kaboard/internal/model"
)

func TestAddGrantMergesOperations(t *testing.T) {
	p := &model.KafkaUser{}
	addGrant(p, "topic", "integrasi.", "prefixed", "READ")
	addGrant(p, "topic", "integrasi.", "prefixed", "DESCRIBE")
	addGrant(p, "topic", "integrasi.", "literal", "READ")
	addGrant(p, "group", "app2-", "prefixed", "READ")
	if len(p.Grants) != 3 || !slices.Equal(p.Grants[0].Operations, []string{"READ", "DESCRIBE"}) {
		t.Fatalf("got %+v", p.Grants)
	}
}

func TestGrantValidation(t *testing.T) {
	bad := []struct {
		user string
		g    model.KafkaGrant
	}{
		{"app 2", model.KafkaGrant{Resource: "topic", Name: "x"}},
		{"app2", model.KafkaGrant{Resource: "cluster", Name: "x"}},
		{"app2", model.KafkaGrant{Resource: "topic", Name: ""}},
		{"app2", model.KafkaGrant{Resource: "topic", Name: "x", Pattern: "match"}},
	}
	for _, c := range bad {
		if _, err := grantACLs(c.user, c.g); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q %+v: want ErrInvalid, got %v", c.user, c.g, err)
		}
	}
	if _, err := grantACLs("app2", model.KafkaGrant{Resource: "group", Name: "app2-", Pattern: "prefixed"}); err != nil {
		t.Fatal(err)
	}
}
