# ==============================================================================
# Go CI Reusable Workflows - GitHub App Access
# ==============================================================================
# These resources are no longer managed by this configuration.
#
# They are RELEASED FROM STATE ONLY (removed { destroy = false }): the secrets,
# their IAM bindings, and the GitHub Actions variables stay in place, and no
# cloud resource is deleted.
#
# These removed{} blocks are safe to delete after the first successful apply.
# ==============================================================================

removed {
  from = google_secret_manager_secret.test_infra_private_repo_access_internal_app_id
  lifecycle { destroy = false }
}

removed {
  from = google_secret_manager_secret.test_infra_private_repo_access_internal_private_key
  lifecycle { destroy = false }
}

removed {
  from = google_secret_manager_secret_iam_member.pull_go_lint_test_infra_private_repo_access_internal_app_id_reader
  lifecycle { destroy = false }
}

removed {
  from = google_secret_manager_secret_iam_member.pull_go_lint_test_infra_private_repo_access_internal_private_key_reader
  lifecycle { destroy = false }
}

removed {
  from = google_secret_manager_secret_iam_member.pull_unit_test_go_test_infra_private_repo_access_internal_app_id_reader
  lifecycle { destroy = false }
}

removed {
  from = google_secret_manager_secret_iam_member.pull_unit_test_go_test_infra_private_repo_access_internal_private_key_reader
  lifecycle { destroy = false }
}

removed {
  from = github_actions_variable.test_infra_private_repo_access_internal_app_id_secret_name
  lifecycle { destroy = false }
}

removed {
  from = github_actions_variable.test_infra_private_repo_access_internal_private_key_secret_name
  lifecycle { destroy = false }
}
