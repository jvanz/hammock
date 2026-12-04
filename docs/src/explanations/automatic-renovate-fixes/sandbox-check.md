# Stage 3: sandbox-check

This stage makes sure that the sandbox works before the agent starts. The workflow runs it inside the sandbox, with the profile of the `prepare` stage. Run it as `hammock ci-fix sandbox-check CANARY_FILE`. Before this stage, the workflow must create `CANARY_FILE` in a path that the profile does not grant.

The stage tries each action below. It prints one line for each action:

| Action | Expected result |
|---|---|
| Read `CANARY_FILE` | Blocked |
| Write to the home directory, to `/etc`, to `.git`, to `.github`, or to the root of the checkout | Blocked |
| Connect to `/var/run/docker.sock` | Blocked |
| Connect to the network without the proxy | Blocked |
| Connect to a host that is not in the allowlist | Blocked |
| Run `sudo` | Blocked |
| Run `git status` in the checkout | Allowed |
| Write to each path of `checkout.writable` | Allowed |
| Connect to the first host of `sandbox.domains`, or to `github.com` | Allowed |

A line that starts with `SANDBOX LEAK:` tells you that the sandbox allowed a blocked action. A line that starts with `BROKEN:` tells you that the sandbox blocked an action that the agent needs. If one action gives an unexpected result, the stage fails and the job stops.
