# Choose a model

The agent calls the model through a proxy in the sandbox. The proxy adds the key, and the agent never sees it.

## Use GitHub Copilot models

This is the default. You do not need a secret.

1. Give the fix job this permission:

   ```yaml
   permissions:
     contents: read
     copilot-requests: write
   ```

2. Leave `llm-key`, `llm-url`, `llm-api`, and `llm-headers` at their defaults.
3. To use another Copilot model, set the `model` input of the action and of `ci-fix-open-pr.yml`.

## Use another model provider

1. Store the key of the provider as a secret of the repository.
2. Set all five inputs. The default of `llm-headers` is for Copilot only, so set it to `{}` or to the headers that your provider needs.
3. Remove `copilot-requests: write` from the job. It is not needed.

Example for a provider with an OpenAI-compatible API:

```yaml
- uses: moio/hammock/actions/ci-fix@<sha> # v0.1.0
  with:
    model: <model name>
    llm-url: https://<provider host>/v1
    llm-api: openai-completions
    llm-key: ${{ secrets.LLM_KEY }}
    llm-headers: "{}"
    hammock-version: v0.1.0
    hammock-sha256: <sha256 of hammock_linux_amd64.tar.gz>
```

For a provider with a different API, set `llm-api` to the matching name from [pi](https://pi.dev). Use `anthropic-messages` for the [Anthropic](https://docs.anthropic.com) API.

These examples are not tested yet. Check the first run of your setup.

The `open-pr` part also takes the `model` input. Use the same value there.

## Inputs

The action takes these inputs for the model:

| Input | Default |
|---|---|
| `model` (also of `ci-fix-open-pr.yml`) | `claude-sonnet-5.5` |
| `llm-key` | `github.token` (the [Copilot](https://github.com/features/copilot) models) |
| `llm-url` | `https://api.githubcopilot.com` |
| `llm-api` | `openai-completions` |
| `llm-headers` | `{"Copilot-Integration-Id":"agentic-workflows"}` |
