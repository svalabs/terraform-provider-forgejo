package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccOrganizationLabelResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing (non-existent org by ID)
			{
				Config: providerConfig + `
resource "forgejo_organization_label" "test" {
	organization_id = 1011
	name            = "bug"
	color           = "#ee0701"
}`,
				ExpectError: regexp.MustCompile("Organization with ID 1011 not found"),
			},
			// Create and Read testing (non-existent org by name)
			{
				Config: providerConfig + `
resource "forgejo_organization_label" "test" {
	organization = "non-existent"
	name         = "bug"
	color        = "#ee0701"
}`,
				ExpectError: regexp.MustCompile("Organization with name \"non-existent\" not found"),
			},
			// Create and Read testing (invalid color)
			{
				Config: providerConfig + `
resource "forgejo_organization_label" "test" {
	organization = "non-existent"
	name         = "bug"
	color        = "red"
}`,
				ExpectError: regexp.MustCompile("must be a 6-digit hex color"),
			},
			// Create and Read testing
			{
				Config: providerConfig + `
resource "forgejo_organization" "test" {
	name = "test_org"
}
resource "forgejo_organization_label" "test_by_id" {
	organization_id = forgejo_organization.test.id
	name            = "bug"
	color           = "#EE0701"
}
resource "forgejo_organization_label" "test_by_name" {
	organization = forgejo_organization.test.name
	name         = "kind/feature"
	color        = "00aabb"
	description  = "New feature"
	exclusive    = true
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_organization_label.test_by_id", plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction("forgejo_organization_label.test_by_name", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("organization"), knownvalue.StringExact("test_org")),
					statecheck.CompareValuePairs("forgejo_organization_label.test_by_id", tfjsonpath.New("organization_id"), "forgejo_organization.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("name"), knownvalue.StringExact("bug")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("color"), knownvalue.StringExact("#EE0701")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("exclusive"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("is_archived"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("url"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("organization"), knownvalue.StringExact("test_org")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("organization_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("name"), knownvalue.StringExact("kind/feature")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("color"), knownvalue.StringExact("00aabb")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("description"), knownvalue.StringExact("New feature")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("exclusive"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("is_archived"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("url"), knownvalue.NotNull()),
				},
			},
			// Update and Read testing
			{
				Config: providerConfig + `
resource "forgejo_organization" "test" {
	name = "test_org"
}
resource "forgejo_organization_label" "test_by_id" {
	organization_id = forgejo_organization.test.id
	name            = "kind/bug"
	color           = "#d73a4a"
	description     = "Something is not working"
	exclusive       = true
}
resource "forgejo_organization_label" "test_by_name" {
	organization = forgejo_organization.test.name
	name         = "kind/feature"
	color        = "00aabb"
	description  = ""
	exclusive    = false
	is_archived  = true
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_organization_label.test_by_id", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("forgejo_organization_label.test_by_name", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("organization"), knownvalue.StringExact("test_org")),
					statecheck.CompareValuePairs("forgejo_organization_label.test_by_id", tfjsonpath.New("organization_id"), "forgejo_organization.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("name"), knownvalue.StringExact("kind/bug")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("color"), knownvalue.StringExact("#d73a4a")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("description"), knownvalue.StringExact("Something is not working")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("exclusive"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("is_archived"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("organization"), knownvalue.StringExact("test_org")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("organization_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("name"), knownvalue.StringExact("kind/feature")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("color"), knownvalue.StringExact("00aabb")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("description"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("exclusive"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("is_archived"), knownvalue.Bool(true)),
				},
			},
			// Changing the parent organization recreates the resource
			{
				Config: providerConfig + `
resource "forgejo_organization" "test" {
	name = "test_org"
}
resource "forgejo_organization" "new_test" {
	name = "new_test_org"
}
resource "forgejo_organization_label" "test_by_id" {
	organization_id = forgejo_organization.new_test.id
	name            = "kind/bug"
	color           = "#d73a4a"
	description     = "Something is not working"
	exclusive       = true
}
resource "forgejo_organization_label" "test_by_name" {
	organization = forgejo_organization.new_test.name
	name         = "kind/feature"
	color        = "00aabb"
	description  = ""
	exclusive    = false
	is_archived  = true
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_organization_label.test_by_id", plancheck.ResourceActionReplace),
						plancheck.ExpectResourceAction("forgejo_organization_label.test_by_name", plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("organization"), knownvalue.StringExact("new_test_org")),
					statecheck.CompareValuePairs("forgejo_organization_label.test_by_id", tfjsonpath.New("organization_id"), "forgejo_organization.new_test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("name"), knownvalue.StringExact("kind/bug")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("color"), knownvalue.StringExact("#d73a4a")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("organization"), knownvalue.StringExact("new_test_org")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("organization_id"), knownvalue.Int64Exact(0)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("name"), knownvalue.StringExact("kind/feature")),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("color"), knownvalue.StringExact("00aabb")),
				},
			},
			// Update and Read testing (archive on destroy)
			{
				Config: providerConfig + `
resource "forgejo_organization" "test" {
	name = "test_org"
}
resource "forgejo_organization" "new_test" {
	name = "new_test_org"
}
resource "forgejo_organization_label" "test_by_id" {
	organization_id    = forgejo_organization.new_test.id
	name               = "kind/bug"
	color              = "#d73a4a"
	description        = "Something is not working"
	exclusive          = true
	archive_on_destroy = true
}
resource "forgejo_organization_label" "test_by_name" {
	organization = forgejo_organization.new_test.name
	name         = "kind/feature"
	color        = "00aabb"
	description  = ""
	exclusive    = false
	is_archived  = true
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_organization_label.test_by_id", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("forgejo_organization_label.test_by_name", plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("archive_on_destroy"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_id", tfjsonpath.New("is_archived"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("archive_on_destroy"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("forgejo_organization_label.test_by_name", tfjsonpath.New("is_archived"), knownvalue.Bool(true)),
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}
