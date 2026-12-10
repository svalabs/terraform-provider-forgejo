# Import an existing membership using the organization, team, and username.
terraform import forgejo_team_member.membership test_org/org_test_team/test_user

# If you know the numeric team ID, team_id/username is also accepted.
# terraform import forgejo_team_member.membership 42/test_user
