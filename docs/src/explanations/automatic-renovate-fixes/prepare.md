# Stage 2: prepare

This stage writes the files that the sandbox needs before it starts. It runs on the runner, outside the sandbox. Run it as `hammock ci-fix prepare DIR`, where `DIR` is the directory of the run on the runner.

It reads these environment variables:

| Variable | Value |
|---|---|
| `HAMMOCK_LLM_URL` | The URL of the model provider. The default is `https://api.githubcopilot.com`. |
| `HAMMOCK_PI_DIR` | The configuration directory of pi. |
| `HAMMOCK_MODEL` | The model of the agent. |
| `HAMMOCK_LLM_API` | The API of the model provider, as pi names it. |
| `HAMMOCK_LLM_HEADERS` | Headers for the model provider, as a JSON object. |

The stage does these steps:

1. It creates the directories of `sandbox.caches` and `sandbox.created`. The sandbox cannot create them itself.
2. It writes `DIR/profile.json`, the [nono](https://nono.sh) profile. The profile adds the values of `sandbox` to a built-in base. The proxy forwards the requests of the model to `HAMMOCK_LLM_URL`.
3. It writes `HAMMOCK_PI_DIR/models.json`, the provider configuration of pi. pi reaches the proxy of the sandbox on its port, and the proxy adds the key of the model to each request.
4. It writes `DIR/prompt.md`, the prompt of the agent. The prompt holds the core text, the writable and protected paths, and the text of the `prompt.addendum` file.

The stage fails in these cases:

- The `prompt.addendum` file does not exist.
- `HAMMOCK_PI_DIR` is empty.
- `HAMMOCK_LLM_HEADERS` is not a JSON object.
