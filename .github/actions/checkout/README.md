# Custom Checkout Action

This action checks out a repository so your workflow can access its contents. It supports checking out a single branch, tag, or commit SHA, and is designed to work with pull request workflows, including **pull_request_target**.

## Features
- Checks out code from a pull request merge commit for secure workflows validation of the proper code.
- Supports standard branch/tag/commit checkout for other event types.
- Includes a security sanity check to ensure the checked-out code matches the expected pull request head SHA (see [actions/checkout#518](https://github.com/actions/checkout/issues/518)).
- Configurable fetch depth.

## Inputs
| Name         | Description                                                      | Required | Default |
|--------------|------------------------------------------------------------------|----------|---------|
| **fetch-depth**  | The number of commits to fetch. It must be greater than or equal to 4 for the sanity check to pass.      | false    | `5`      |

## Usage
To use this custom checkout action in your workflow, add the following step. Replace `<commit-sha>` with the full SHA of a commit on the `main` branch:
```yaml
- name: Checkout PR code
  uses: kyma-project/test-infra/.github/actions/checkout@<commit-sha> # main
```

## How It Works
- For **pull_request** and **pull_request_target** events, the action checks out the PR merge commit for accurate testing.
- For other events, the action performs a standard checkout.

