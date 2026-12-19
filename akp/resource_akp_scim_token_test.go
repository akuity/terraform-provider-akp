//go:build !unit

package akp

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	httpctx "github.com/akuity/grpc-gateway-client/pkg/http/context"
)

const scimTokenResourceName = "akp_scim_token.test"

// runSCIMTokenResource creates, imports and replaces a token. A token has no
// update, so a new description or expiry must issue a new id and secret. The
// organization needs the SCIM feature and a verified domain.
func runSCIMTokenResource(t *testing.T) {
	desc := fmt.Sprintf("tf-acc-%s", acctest.RandString(8))
	descReplaced := fmt.Sprintf("tf-acc-%s-new", acctest.RandString(8))

	var firstID, firstSecret, secondID, secondSecret string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSCIMTokenDestroyed,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + testAccSCIMTokenConfig(desc, 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(scimTokenResourceName, "description", desc),
					resource.TestMatchResourceAttr(scimTokenResourceName, "secret", regexp.MustCompile(`^akp_.+`)),
					resource.TestMatchResourceAttr(scimTokenResourceName, "endpoint", regexp.MustCompile(`/api/scim/v2/organizations/.+`)),
					resource.TestCheckResourceAttrSet(scimTokenResourceName, "create_time"),
					resource.TestCheckResourceAttr(scimTokenResourceName, "expire_time", ""),
					testAccCheckSCIMTokenExists(true),
					captureApiKeyState(scimTokenResourceName, &firstID, &firstSecret),
				),
			},
			{
				ResourceName:      scimTokenResourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The server cannot return the secret again.
				ImportStateVerifyIgnore: []string{"secret"},
			},
			{
				Config: providerConfig + testAccSCIMTokenConfig(descReplaced, 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(scimTokenResourceName, "description", descReplaced),
					expectApiKeyReplaced(scimTokenResourceName, &firstID, &firstSecret),
					captureApiKeyState(scimTokenResourceName, &secondID, &secondSecret),
				),
			},
			{
				Config: providerConfig + testAccSCIMTokenConfig(descReplaced, 30),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(scimTokenResourceName, "expire_in_days", "30"),
					resource.TestMatchResourceAttr(scimTokenResourceName, "expire_time", regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T`)),
					expectApiKeyReplaced(scimTokenResourceName, &secondID, &secondSecret),
				),
			},
		},
	})
}

func testAccSCIMTokenConfig(description string, expireInDays int) string {
	expireLine := ""
	if expireInDays > 0 {
		expireLine = fmt.Sprintf("  expire_in_days = %d\n", expireInDays)
	}
	return fmt.Sprintf(`
resource "akp_scim_token" "test" {
  description = %q
%s}
`, description, expireLine)
}

// testAccCheckSCIMTokenExists checks the server holds, or no longer holds,
// every akp_scim_token in state.
func testAccCheckSCIMTokenExists(want bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		cli := getTestAkpCli()
		if cli == nil {
			return fmt.Errorf("could not get test client")
		}
		ctx := httpctx.SetAuthorizationHeader(context.Background(), cli.Cred.Scheme(), cli.Cred.Credential())
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "akp_scim_token" || rs.Primary.ID == "" {
				continue
			}
			tokens, _, err := listSCIMTokens(ctx, cli)
			if err != nil {
				return fmt.Errorf("list SCIM tokens: %w", err)
			}
			if got := findSCIMToken(tokens, rs.Primary.ID) != nil; got != want {
				return fmt.Errorf("SCIM token %s exists=%t, want %t", rs.Primary.ID, got, want)
			}
		}
		return nil
	}
}

func testAccCheckSCIMTokenDestroyed(s *terraform.State) error {
	return testAccCheckSCIMTokenExists(false)(s)
}
