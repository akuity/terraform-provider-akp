//go:build !acc

package akp

import (
	"reflect"
	"testing"
	"time"

	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/types/known/timestamppb"

	orgcv1 "github.com/akuity/api-client-go/pkg/api/gen/organization/v1"
	"github.com/akuity/terraform-provider-akp/akp/types"
)

type SCIMTokenSuite struct {
	suite.Suite
}

func TestSCIMToken(t *testing.T) {
	suite.Run(t, new(SCIMTokenSuite))
}

// If this fails, a field was added to or removed from types.SCIMToken: update
// the schema attributes to match.
func (s *SCIMTokenSuite) TestNoNewFields() {
	s.Len(getSCIMTokenAttributes(), reflect.TypeFor[types.SCIMToken]().NumField())
}

func (s *SCIMTokenSuite) TestApplyResponse() {
	created := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	expires := created.AddDate(0, 0, 90)
	const endpoint = "https://portal.example/api/scim/v2/organizations/org-1"

	testCases := map[string]struct {
		state      types.SCIMToken
		token      *orgcv1.SCIMToken
		secret     string
		wantSecret string
		wantExpire string
		wantDays   tftypes.Int64
	}{
		"create stores the secret returned once": {
			state:      types.SCIMToken{Secret: tftypes.StringUnknown()},
			token:      &orgcv1.SCIMToken{Id: "tok-1", Description: "okta", CreateTime: timestamppb.New(created), ExpireTime: timestamppb.New(expires)},
			secret:     "akp_new",
			wantSecret: "akp_new",
			wantExpire: "2027-03-01T10:00:00Z",
			wantDays:   tftypes.Int64Value(90),
		},
		"read keeps the secret in state": {
			state:      types.SCIMToken{Secret: tftypes.StringValue("akp_kept")},
			token:      &orgcv1.SCIMToken{Id: "tok-1", Description: "okta", CreateTime: timestamppb.New(created)},
			wantSecret: "akp_kept",
			wantExpire: "",
		},
		"import recovers the lifetime from the expiry": {
			state:      types.SCIMToken{Secret: tftypes.StringNull(), ExpireInDays: tftypes.Int64Null()},
			token:      &orgcv1.SCIMToken{Id: "tok-1", Description: "okta", CreateTime: timestamppb.New(created), ExpireTime: timestamppb.New(expires.Add(time.Second))},
			wantSecret: "",
			wantExpire: "2027-03-01T10:00:01Z",
			wantDays:   tftypes.Int64Value(90),
		},
		"a configured lifetime is kept": {
			state:      types.SCIMToken{Secret: tftypes.StringValue("akp_kept"), ExpireInDays: tftypes.Int64Value(30)},
			token:      &orgcv1.SCIMToken{Id: "tok-1", Description: "okta", CreateTime: timestamppb.New(created), ExpireTime: timestamppb.New(expires)},
			wantSecret: "akp_kept",
			wantExpire: "2027-03-01T10:00:00Z",
			wantDays:   tftypes.Int64Value(30),
		},
		"import has no secret to recover": {
			state:      types.SCIMToken{Secret: tftypes.StringNull()},
			token:      &orgcv1.SCIMToken{Id: "tok-1", Description: "okta", CreateTime: timestamppb.New(created)},
			wantSecret: "",
			wantExpire: "",
		},
	}
	for name, tc := range testCases {
		s.Run(name, func() {
			data := tc.state

			applySCIMTokenResponse(&data, tc.token, tc.secret, endpoint)

			s.Equal("tok-1", data.ID.ValueString())
			s.Equal(tc.wantDays.ValueInt64(), data.ExpireInDays.ValueInt64())
			s.Equal("okta", data.Description.ValueString())
			s.Equal(endpoint, data.Endpoint.ValueString())
			s.Equal("2026-12-01T10:00:00Z", data.CreateTime.ValueString())
			s.Equal(tc.wantSecret, data.Secret.ValueString())
			s.False(data.Secret.IsNull() || data.Secret.IsUnknown())
			s.Equal(tc.wantExpire, data.ExpireTime.ValueString())
		})
	}
}

func (s *SCIMTokenSuite) TestFindToken() {
	tokens := []*orgcv1.SCIMToken{{Id: "tok-1"}, {Id: "tok-2"}}

	s.Equal("tok-2", findSCIMToken(tokens, "tok-2").GetId())
	s.Nil(findSCIMToken(tokens, "tok-3"))
}
