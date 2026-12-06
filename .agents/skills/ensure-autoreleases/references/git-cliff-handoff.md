# From a git-cliff draft to a release from the tested tag

Use this split when `cliff.toml` already produces the repo’s versions and grouped notes. Keep the existing action and CLI pins, tag filters, PR metadata integration, and artifact jobs. Do not copy the draft as release input: a push can replace it between the test run and publication.

## Check and tag (cron or dispatch)

1. Run from the trusted default branch. Check out its candidate SHA with `persist-credentials: false`, full history, and tags. Record the current stable baseline using the repo’s release policy. Require eligible commits in that range; git-cliff can exit successfully with nothing to release.
2. Reuse the repo’s required CI for that SHA. For example, check the most recent attempt of each required workflow from its trusted source: its `head_sha` must equal the candidate and the required test jobs must have completed with `success`. A successful workflow containing skipped tests is not enough. Keep testing separate from jobs that can write tags.
3. Run the existing git-cliff action against that checkout with `--unreleased --bump --strip all`, the existing `cliff.toml`, GitHub integration, and `OUTPUT: RELEASE_NOTES.md`. Use the action’s `version` output **as is** (the CLI equivalent for the version alone is `--bumped-version`). Require a valid version and nonempty notes. Capture both before tagging so a later PR title edit or a new tag cannot change the notes on retry.
4. Under a shared release-writer lock, confirm the remote baseline has not changed. If it has, stop and reevaluate. For a repo that accepts annotated tags, the tag itself can store the notes durably; after validating the tag name and setting the repo’s tagger identity, pass `GH_TOKEN` explicitly to `git push` (since `persist-credentials: false` leaves the checkout unauthenticated):

   ```sh
   git tag --cleanup=verbatim -F RELEASE_NOTES.md -- "$version" "$candidate_sha"
   git -c "http.https://github.com/.extraheader=AUTHORIZATION: basic $(printf 'x-access-token:%s' "$GH_TOKEN" | base64 -w0)" \
     push origin "refs/tags/$version"
   gh workflow run publish.yml --ref "$default_branch" -f "tag=$version"
   ```

   Use `contents: write` for tagging and `actions: write` for dispatch. Never force-push. If dispatch fails after the push, surface the last command with the actual tag. Where tag signing, a different tag type, or existing release rules preclude this approach, reuse a durable release record keyed by tag and SHA, or report the missing capability.

## Publish (dispatch with an existing tag)

Run the trusted publisher from the default branch. Treat the input as a tag name, not a checkout expression: pass it (and any downstream `steps.*.outputs.*` values) via environment variables rather than inline `${{ ... }}` expansion in `run:`, validate it against release policy, and fetch the exact `refs/tags/…`. Verify it is a release tag created by the gated path (for example, restrict writes to that tag namespace) before granting delivery permissions. Serialize delivery per tag. Check out the tag’s peeled commit with `persist-credentials: false` for every build.

For the annotated-tag example, if the release is absent, create it from the stored notes:

```sh
gh release create "$tag" --verify-tag --title "$tag" --notes-from-tag
```

Distinguish “not found” from an API error. If the matching release already exists, verify it and continue with missing artifacts. Reuse the existing package, image and binary jobs for that tag: compare published identity or digest before skipping an upload. A conflict is a failure, not permission to overwrite. Do not count creation of the GitHub release alone as completed delivery.

When replacing the machine-owned draft flow, propose retiring its push writer in the same change: the published release is now the durable notes surface. Reconcile any remaining machine-owned draft for the candidate version before publication without deleting its tag or unrelated drafts. If previews must continue, coordinate the draft writer and publisher so a refresh cannot replace a release being delivered. Adapt any former `release: published` consumers to this explicit handoff before enabling the schedule.
