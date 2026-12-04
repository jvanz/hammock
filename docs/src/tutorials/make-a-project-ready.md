# Make a project ready: the essential level

In this tutorial, you create a small Go project and bring it to the `essential` level. The project has code and tests, but no license, no `AGENTS.md`, no `CONTRIBUTING.md`, and no templates. At the end, the project passes all `essential` skills.

Tutorials 2 and 3 continue with the same project. It takes about 20 minutes.

You need:

- [Go](https://go.dev), [Git](https://git-scm.com), and Node.js (it provides the `npx` command).
- A coding agent that supports the [Agent Skills](https://agentskills.io) format.

## 1. Create the project

Run these commands in an empty folder:

```sh
mkdir hello-hammock && cd hello-hammock
git init
go mod init example.com/hello-hammock
mkdir -p libs/greeter app
```

Create `libs/greeter/greeter.go`. This package stands for a dependency of the project:

```go
// Package greeter builds greetings.
package greeter

// Greet returns a greeting for name.
func Greet(name string) string {
	return "Hello, " + name + "!"
}
```

Create `app/app.go`:

```go
// Package app is the application code.
package app

import "example.com/hello-hammock/libs/greeter"

// Message returns the message of the application.
func Message() string {
	return greeter.Greet("Hammock")
}
```

Create `app/app_test.go`:

```go
package app

import "testing"

func TestMessage(t *testing.T) {
	if got := Message(); got != "Hello, Hammock!" {
		t.Fatalf("got %q", got)
	}
}
```

Create a `Makefile`. The indent of each command is one tab character:

```make
test:
	go test ./...

lint:
	go vet ./...
```

Make sure that the project works, and commit it:

```sh
make test lint
git add -A
git commit -m "chore: create the project"
```

Both commands must pass.

## 2. Install the skills

Run this command in the project. When it asks, select all the skills and your agent:

```sh
npx skills add moio/hammock
```

## 3. Check the project

Start your agent in the project. Type this request:

```text
Is this project hammock ready?
```

The agent checks the skills of the `essential` level. It changes nothing. Then it prints a report with one line for each skill.

Expect `ensure-license`, `ensure-agents`, `ensure-contributing`, and `ensure-github-templates` to be 🔴. The project has none of these files. Expect `ensure-readme` to be 🔴 too, because the project has no README.

The wording of the agent can differ from this tutorial. The marks must agree.

## 4. Fix the findings

The agent offers two ways to continue. Choose "step by step". For each skill, the agent proposes a change, and you approve it.

Expect these questions:

- `ensure-license`: the agent asks for the license and the name of the copyright holder. Answer `MIT` and your name.
- `ensure-readme`: the agent drafts a one-paragraph description from the code. Read it, and correct it if it is wrong.
- `ensure-agents` and `ensure-contributing`: the agent shows a draft that uses the commands of the `Makefile`. Make sure that the commands are `make test` and `make lint`.
- `ensure-github-templates`: the agent creates the issue forms and the pull request template.

## 5. Review and commit

Run this command:

```sh
git status
```

You see new files: `LICENSE`, `README.md`, `AGENTS.md`, `CONTRIBUTING.md`, and a `.github` folder with the templates. Read them. Then commit:

```sh
git add -A
git commit -m "docs: add the essential files"
```

Hammock never commits for you.

## 6. Check again

Type the request again:

```text
Is this project hammock ready?
```

The report now says that the project passes the `essential` level. The agent names `recommended` as the next level.

## What you learned

- A sweep checks one level at a time.
- Every fix needs your approval.
- A skill that meets its rule changes nothing when it runs again.

## Next

[Climb to the recommended level](climb-to-recommended.md).
