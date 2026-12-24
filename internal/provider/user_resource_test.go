package provider_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v4"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Forgejo asks for a new password only one time. An update of another attribute
// must not ask again after the user has set it.
func TestAccUserResourceKeepsChangedPassword(t *testing.T) {
	const newPassword = "chosen-by-the-user-1"
	config := func(fullName string) string {
		return providerConfig + fmt.Sprintf(`
resource "forgejo_user" "test" {
	login     = "tftest_password"
	email     = "tftest_password@localhost.localdomain"
	password  = "passw0rd"
	full_name = "%s"
}`, fullName)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: config("Before"),
			},
			// Update and Read testing (after the user has set a new password)
			{
				PreConfig: func() {
					client, err := forgejo.NewClient(forgejoTestHost, forgejo.SetToken(os.Getenv("FORGEJO_API_TOKEN")))
					if err != nil {
						t.Fatal(err)
					}
					_, err = client.AdminEditUser("tftest_password", forgejo.EditUserOption{
						Password:           newPassword,
						MustChangePassword: new(false),
					})
					if err != nil {
						t.Fatal(err)
					}
				},
				Config: config("After"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: func(_ *terraform.State) error {
					// Forgejo refuses this request while the user must set a new password.
					client, err := forgejo.NewClient(forgejoTestHost, forgejo.SetBasicAuth("tftest_password", newPassword))
					if err != nil {
						return err
					}
					user, _, err := client.GetMyUserInfo()
					if err != nil {
						return fmt.Errorf("user cannot use the new password: %w", err)
					}
					if user.FullName != "After" {
						return fmt.Errorf("full name is %q", user.FullName)
					}
					return nil
				},
			},
		},
	})
}

func TestAccUserResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login    = "tftest"
	email    = "tftest@localhost.localdomain"
	password = "passw0rd"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_create_organization"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_git_hook"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_import_local"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("deactivate_on_destroy"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("max_repo_creation"), knownvalue.Int64Exact(-1)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("must_change_password"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("send_notify"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("public")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact("")),
					statecheck.ExpectSensitiveValue("forgejo_user.test", tfjsonpath.New("password")),
				},
			},
			// Create and Read testing (duplicate login)
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login    = "tftest"
	email    = "tftest@localhost.localdomain"
	password = "passw0rd"
}
resource "forgejo_user" "duplicate" {
	login    = "tftest"
	email    = "tftest@localhost.localdomain"
	password = "passw0rd"
}`,
				ExpectError: regexp.MustCompile("Input validation error: user already exists"),
			},
			// Import testing (non-existent resource)
			{
				ResourceName:  "forgejo_user.test",
				ImportState:   true,
				ImportStateId: "non-existent",
				ExpectError:   regexp.MustCompile("User with name 'non-existent' not found"),
			},
			// Import testing
			{
				ResourceName:            "forgejo_user.test",
				ImportState:             true,
				ImportStateId:           "tftest",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			// Recreate and Read testing
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login    = "tftest1"
	email    = "tftest1@localhost.localdomain"
	password = "passw1rd"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_create_organization"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_git_hook"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_import_local"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("deactivate_on_destroy"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("max_repo_creation"), knownvalue.Int64Exact(-1)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("must_change_password"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("send_notify"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("public")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact("")),
					statecheck.ExpectSensitiveValue("forgejo_user.test", tfjsonpath.New("password")),
				},
			},
			// Update and Read testing
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login       = "tftest1"
	email       = "tftest1@localhost.localdomain"
	password    = "passw1rd"
	description = "Purely for testing... 123"
	visibility  = "limited"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_create_organization"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_git_hook"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_import_local"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("deactivate_on_destroy"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("Purely for testing... 123")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("max_repo_creation"), knownvalue.Int64Exact(-1)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("must_change_password"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("send_notify"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("limited")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact("")),
					statecheck.ExpectSensitiveValue("forgejo_user.test", tfjsonpath.New("password")),
				},
			},
			// Recreate and Read testing
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login                = "tftest1"
	email                = "tftest1@localhost.localdomain"
	password             = "passw1rd"
	active               = false
	admin                = true
	description          = "Purely for testing... 456"
	location             = "Mêlée Island"
	must_change_password = false
	prohibit_login       = true
	restricted           = true
	send_notify          = false
	visibility           = "private"
	website              = "` + forgejoTestHost + `"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_create_organization"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_git_hook"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_import_local"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("deactivate_on_destroy"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("Purely for testing... 456")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("Mêlée Island")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("max_repo_creation"), knownvalue.Int64Exact(-1)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("must_change_password"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("send_notify"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("private")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact(forgejoTestHost)),
					statecheck.ExpectSensitiveValue("forgejo_user.test", tfjsonpath.New("password")),
				},
			},
			// Update and Read testing
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login                     = "tftest1"
	email                     = "tftest1@localhost.localdomain"
	password                  = "passw1rd"
	allow_git_hook            = true
	allow_import_local        = true
	allow_create_organization = false
	max_repo_creation         = 10
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_create_organization"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_git_hook"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_import_local"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("deactivate_on_destroy"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("max_repo_creation"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("must_change_password"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("send_notify"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("private")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact("")),
					statecheck.ExpectSensitiveValue("forgejo_user.test", tfjsonpath.New("password")),
				},
			},
			// Update and Read testing
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login                     = "tftest1"
	email                     = "tftest1@localhost.localdomain"
	password                  = "passw1rd"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_create_organization"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_git_hook"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_import_local"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("deactivate_on_destroy"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("max_repo_creation"), knownvalue.Int64Exact(-1)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("must_change_password"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("send_notify"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("private")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact("")),
					statecheck.ExpectSensitiveValue("forgejo_user.test", tfjsonpath.New("password")),
				},
			},
			// Deactivate on destroy testing -- creation/updating
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login                 = "tftest1"
	email                 = "tftest1@localhost.localdomain"
	password              = "passw1rd"
	deactivate_on_destroy = true
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_create_organization"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_git_hook"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_import_local"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("deactivate_on_destroy"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("max_repo_creation"), knownvalue.Int64Exact(-1)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("must_change_password"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("send_notify"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("private")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact("")),
					statecheck.ExpectSensitiveValue("forgejo_user.test", tfjsonpath.New("password")),
				},
			},
			// Deactivate on destroy testing -- destroying
			{
				Config: providerConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionDestroy),
					},
				},
			},
			// Deactivate on destroy testing -- reading after destroy
			{
				Config: providerConfig + `
data "forgejo_user" "test" {
	login = "tftest1"
}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest1")),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("private")),
					statecheck.ExpectKnownValue("data.forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact("")),
				},
			},
			// Deactivate on destroy testing -- importing reactivates
			{
				Config: providerConfig + `
resource "forgejo_user" "test" {
	login                 = "tftest1"
	email                 = "tftest1@localhost.localdomain"
	password              = "passw1rd"
}
data "forgejo_user" "import_test" {
	login = "tftest1"
}
import {
	id = "tftest1"
	to = forgejo_user.test
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_user.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("active"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("admin"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_create_organization"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_git_hook"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("allow_import_local"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("avatar_url"), knownvalue.StringRegexp(regexp.MustCompile("^"+forgejoTestHost+"/avatars/[0-9a-z]{32}$"))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("deactivate_on_destroy"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("email"), knownvalue.StringRegexp(regexp.MustCompile(`^[0-9a-z]+@[a-z]+\.[a-z]+$`))),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("followers_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("following_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("full_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("html_url"), knownvalue.StringExact(forgejoTestHost+"/tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("language"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("last_login"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("location"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("login"), knownvalue.StringExact("tftest1")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("max_repo_creation"), knownvalue.Int64Exact(-1)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("must_change_password"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("prohibit_login"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("restricted"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("send_notify"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("source_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("starred_repos_count"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("visibility"), knownvalue.StringExact("private")),
					statecheck.ExpectKnownValue("forgejo_user.test", tfjsonpath.New("website"), knownvalue.StringExact("")),
					statecheck.ExpectSensitiveValue("forgejo_user.test", tfjsonpath.New("password")),
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}
