package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAzdopowerplatformResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAzdopowerplatformResourceConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectSensitiveValue("azdopowerplatform_service_connection.test", tfjsonpath.New("client_secret")),
				},
			},
			{
				Config: testAccAzdopowerplatformResourceConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("azdopowerplatform_service_connection.test", tfjsonpath.New("typ"), knownvalue.StringExact("powerplatform-spn")),
				},
			},
		},
	})
}

func testAccAzdopowerplatformResourceConfig() string {
	return `
provider "azdopowerplatform" {
    org_service_url       = "https://dev.azure.com/TestOrg"
    personal_access_token = "SECRET"
}

resource "azdopowerplatform_service_connection" "test" {
    project_id      = "123456890"
    name            = "ServiceConnection Name"
    description     = "ServiceConnection Description"
    environment_url = "https://example.crm4.dynamics.com"
    tenant_id       = "12345678-0000-0000-0000-000000000000"
    client_id       = "12345678-0000-0000-0000-000000000000"
    client_secret   = "SECRET"
}
`
}
