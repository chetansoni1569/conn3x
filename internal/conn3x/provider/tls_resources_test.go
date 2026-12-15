// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/zclconf/go-cty/cty"

	"github.com/opentofu/opentofu/internal/providers"
)

func TestTLSDHParamsPlanAndValidate(t *testing.T) {
	r := resourceTypes["conn3x_tls_dh_params"]
	cfg := objFor(r.schema(), map[string]cty.Value{"path": cty.StringVal("/etc/ssl/dh.pem")})
	created := r.plan(providers.PlanResourceChangeRequest{PriorState: cty.NullVal(cfg.Type()), ProposedNewState: cfg, Config: cfg}).PlannedState
	if got := created.GetAttr("size"); !got.RawEquals(cty.NumberIntVal(2048)) {
		t.Fatalf("default size = %#v", got)
	}
	if got := created.GetAttr("id"); !got.RawEquals(cty.StringVal("203.0.113.10:tls_dh_params:/etc/ssl/dh.pem")) {
		t.Fatalf("id = %#v", got)
	}
	prior := withSync(created, true)
	next := objFor(r.schema(), map[string]cty.Value{"path": cty.StringVal("/etc/ssl/dh.pem"), "size": cty.NumberIntVal(4096)})
	resp := r.plan(providers.PlanResourceChangeRequest{PriorState: prior, ProposedNewState: next, Config: next})
	if len(resp.RequiresReplace) != 0 || resp.PlannedState.GetAttr("in_sync").IsKnown() {
		t.Errorf("size change must plan an update: replace %v, in_sync %#v", resp.RequiresReplace, resp.PlannedState.GetAttr("in_sync"))
	}
	for _, size := range []int64{1024, 2050, 8448} {
		bad := objFor(r.schema(), map[string]cty.Value{"path": cty.StringVal("/etc/ssl/dh.pem"), "size": cty.NumberIntVal(size)})
		if diags := r.validate(bad); !diags.HasErrors() {
			t.Errorf("accepted size %d", size)
		}
	}
}
