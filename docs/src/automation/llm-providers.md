# Choose a model

The agent calls a language model through a proxy in the sandbox. The proxy adds the key. The agent never sees the key.

You set the model with inputs of the `actions/ci-fix` action.

| Input | Default | Meaning |
|---|---|---|
| `model` | `claude-sonnet-5.5` | The name of the model |
| `llm-url` | `https://api.githubcopilot.com` | The URL of the provider |
| `llm-api` | `openai-completions` | The type of API, with the name that [pi](https://pi.dev) uses |
| `llm-key` | `github.token` | The key of the provider |
| `llm-headers` | `{"Copilot-Integration-Id":"agentic-workflows"}` | Extra headers, as a JSON object |

## Use GitHub Copilot models

This is the default. You do not need a secret. Give the fix job this permission and keep the other inputs at their defaults:

```yaml
permissions:
  contents: read
  copilot-requests: write
```

To use another [Copilot](https://github.com/features/copilot) model, set `model`.

## Use another provider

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

For a provider with a different API, set `llm-api` to the matching name from pi. Use `anthropic-messages` for the [Anthropic](https://docs.anthropic.com) API.

These examples are not tested yet. Check the first run of your setup.

The `open-pr` part also takes the `model` input, so use the same value there.
