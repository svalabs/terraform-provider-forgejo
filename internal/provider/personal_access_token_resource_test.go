package provider_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccPersonalAccessTokenResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing (non-existent user)
			{
				Config: providerConfig + `
resource "forgejo_personal_access_token" "test" {
	user   = "non_existing_user"
	name   = "tftest"
	scopes = ["all"]
}`,
				ExpectError: regexp.MustCompile("Personal access token for user \"non_existing_user\" not found"),
			},
			// Create and Read testing
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_personal_access_token" "test" {
	user   = forgejo_user.test.login
	name   = "tftest"
	scopes = ["all"]
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_personal_access_token.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("name"), knownvalue.StringExact("tftest")),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("token"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("token_last_eight"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("scopes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("all"),
					})),
				},
			},
			// Duplicate token names are not allowed.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_personal_access_token" "test" {
	user   = forgejo_user.test.login
	name   = "tftest"
	scopes = ["all"]
}
resource "forgejo_personal_access_token" "test1" {
	user   = forgejo_user.test.login
	name   = "tftest"
	scopes = ["all"]
}`,
				ExpectError: regexp.MustCompile("access token name has been used already"),
			},
			// Changing scope recreates the token.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_personal_access_token" "test" {
	user   = forgejo_user.test.login
	name   = "tftest"
	scopes = [
		"read:organization",
		"read:repository"
	]
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_personal_access_token.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("name"), knownvalue.StringExact("tftest")),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("token"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("token_last_eight"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("scopes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("read:organization"),
						knownvalue.StringExact("read:repository"),
					})),
				},
			},
			// Changing name recreates the token.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_personal_access_token" "test" {
	user   = forgejo_user.test.login
	name   = "tftest1"
	scopes = [
		"read:organization",
		"read:repository"
	]
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_personal_access_token.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("name"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("token"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("token_last_eight"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("scopes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("read:organization"),
						knownvalue.StringExact("read:repository"),
					})),
				},
			},
		},
	})
}

func TestAccPersonalAccessTokenResource_Repositories(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccSkipUnlessServerVersion(t, ">= 15.0.0")
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// An empty set would create an unlimited token.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_personal_access_token" "test" {
	user         = forgejo_user.test.login
	name         = "tftest"
	scopes       = ["read:repository"]
	repositories = []
}`,
				ExpectError: regexp.MustCompile(`at least 1`),
			},
			// Repositories need an owner.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_personal_access_token" "test" {
	user         = forgejo_user.test.login
	name         = "tftest"
	scopes       = ["read:repository"]
	repositories = ["repo_one"]
}`,
				ExpectError: regexp.MustCompile(`must be in the format 'owner/name'`),
			},
			// Non-existent repository.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_personal_access_token" "test" {
	user         = forgejo_user.test.login
	name         = "tftest"
	scopes       = ["read:repository"]
	repositories = ["test_user/non_existent"]
}`,
				ExpectError: regexp.MustCompile(`Unable to create personal access token`),
			},
			// Create and Read testing
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_repository" "one" {
	owner = forgejo_user.test.login
	name  = "Repo_One"
}
resource "forgejo_repository" "two" {
	owner = forgejo_user.test.login
	name  = "repo_two"
}
resource "forgejo_personal_access_token" "test" {
	user         = forgejo_user.test.login
	name         = "tftest"
	scopes       = ["read:repository"]
	repositories = [forgejo_repository.one.full_name]
}
data "forgejo_personal_access_token" "test" {
	user = forgejo_user.test.login
	name = forgejo_personal_access_token.test.name
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_personal_access_token.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("repositories"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("test_user/Repo_One"),
					})),
					statecheck.ExpectKnownValue("data.forgejo_personal_access_token.test", tfjsonpath.New("repositories"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("test_user/Repo_One"),
					})),
				},
			},
			// Changing repositories recreates the token.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_repository" "one" {
	owner = forgejo_user.test.login
	name  = "Repo_One"
}
resource "forgejo_repository" "two" {
	owner = forgejo_user.test.login
	name  = "repo_two"
}
resource "forgejo_personal_access_token" "test" {
	user         = forgejo_user.test.login
	name         = "tftest"
	scopes       = ["read:repository"]
	repositories = [forgejo_repository.one.full_name, forgejo_repository.two.full_name]
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_personal_access_token.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("repositories"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("test_user/Repo_One"),
						knownvalue.StringExact("test_user/repo_two"),
					})),
				},
			},
			// The configured spelling is kept.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_repository" "one" {
	owner = forgejo_user.test.login
	name  = "Repo_One"
}
resource "forgejo_repository" "two" {
	owner = forgejo_user.test.login
	name  = "repo_two"
}
resource "forgejo_personal_access_token" "test" {
	user         = forgejo_user.test.login
	name         = "tftest"
	scopes       = ["read:repository"]
	depends_on   = [forgejo_repository.one]
	repositories = ["TEST_USER/repo_one"]
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_personal_access_token.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("repositories"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("TEST_USER/repo_one"),
					})),
				},
			},
			// Removing repositories recreates the token without a limit.
			{
				Config: providerBasicAuthConfig + `
resource "forgejo_user" "test" {
	login    = "test_user"
	password = "password"
	email    = "test_user@example.com"
}
resource "forgejo_repository" "one" {
	owner = forgejo_user.test.login
	name  = "Repo_One"
}
resource "forgejo_repository" "two" {
	owner = forgejo_user.test.login
	name  = "repo_two"
}
resource "forgejo_personal_access_token" "test" {
	user         = forgejo_user.test.login
	name         = "tftest"
	scopes       = ["read:repository"]
}
data "forgejo_personal_access_token" "test" {
	user = forgejo_user.test.login
	name = forgejo_personal_access_token.test.name
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_personal_access_token.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_personal_access_token.test", tfjsonpath.New("repositories"), knownvalue.Null()),
					statecheck.ExpectKnownValue("data.forgejo_personal_access_token.test", tfjsonpath.New("repositories"), knownvalue.Null()),
				},
			},
		},
	})
}

// Servers before version 15 would create an unlimited token, so planning must fail.
func TestAccPersonalAccessTokenResource_RepositoriesUnsupported(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/version" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"14.0.5+gitea-1.22.0"}`))
	}))
	defer server.Close()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
provider "forgejo" {
	host      = "` + server.URL + `"
	api_token = ""
}
resource "forgejo_personal_access_token" "test" {
	user         = "test_user"
	name         = "tftest"
	scopes       = ["read:repository"]
	repositories = ["test_user/test_repo"]
}`,
			ExpectError: regexp.MustCompile("Forgejo 15 or later is required"),
		}},
	})
}

func TestAccPersonalAccessTokenRequiresBasicAuth(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: providerConfig + `
resource "forgejo_personal_access_token" "token_auth" {
	user   = "` + forgejoTestUser + `"
	name   = "test_token_auth_not_allowed"
	scopes = ["read:repository"]
}
`,
			ExpectError: regexp.MustCompile("Authentication method not allowed, use basic-auth"),
		}},
	})
}
