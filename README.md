# nornsctl

CLI for the [Norns](https://github.com/nornscode/norns) durable agent runtime.

## Quickstart

You need Docker running, Homebrew and an Anthropic API key.

```bash
brew install nornscode/tap/nornsctl uv
nornsctl dev up
nornsctl new my-agent
cd my-agent
export ANTHROPIC_API_KEY=sk-ant-...
uv run my-agent-worker
```

That starts a Norns server and an agent worker. In a second terminal, send the agent a message:

```bash
cd my-agent
uv run my-agent-client
```

`nornsctl dev down` stops the server.

## Install

```bash
brew install nornscode/tap/nornsctl
```

Or via Go:

```bash
go install github.com/nornscode/nornsctl@latest
```

Or build from source:

```bash
git clone https://github.com/nornscode/nornsctl.git
cd nornsctl
go build -o nornsctl .
```

## Commands

### Dev server

```
nornsctl dev                                      Start local Norns server (foreground)
nornsctl dev up                                   Start in background
nornsctl dev down                                 Stop server
nornsctl dev status                               Show server status + API key
nornsctl dev logs                                 Tail server logs
nornsctl dev reset                                Stop and delete all data
```

Requires Docker. Runs Postgres and Norns in containers, generates an API key, and stores state in `~/.nornsctl/dev/`. The server listens on port 4000 by default; pass `--port` to change it (e.g. `nornsctl dev --port 4001` if something else owns 4000) and adjust `NORNS_URL` to match.

By default, `nornsctl dev` runs `ghcr.io/nornscode/norns:main`. To test another image:

```bash
nornsctl dev --image local/norns:dev
# or
NORNS_DEV_IMAGE=local/norns:dev nornsctl dev up
```

If pulling the default image fails with an authorization error, make sure the package is public or run `docker login ghcr.io` if you are testing a private package.

### Scaffolding

```
nornsctl new <name> [--template default|slack-bot] [--language python] [--dir .]
```

Generates a ready-to-run agent worker project. Every scaffold ships an `AGENTS.md` that teaches a coding agent (Claude Code, Cursor, …) the full build/test/debug loop, plus a Dockerfile for deployment. The `slack-bot` template adds outbound Slack tools (`post_to_slack`, `list_slack_channels`) wired to a `SLACK_BOT_TOKEN` that never leaves the worker. If `nornsctl dev` is running, the project is automatically configured with the server URL and API key.

### Agents

```
nornsctl agents list                              List agents (apps: Fulla, GoodHype)
nornsctl subagents list                           List subagents
nornsctl subagents show <id>                         Show agent details
nornsctl subagents create --name ... --system-prompt ... Create an agent
nornsctl subagents update <id> --name ...            Update an agent
nornsctl subagents status <id>                       Get agent process status
nornsctl subagents message <id> --content "..." [--wait [--timeout N]]
nornsctl subagents archive <id> [id...] [--force]    Retire agents; runs and history are kept
                                                  Send a message; --wait blocks until the run
                                                  completes, fails, or asks a question
```

### Runs

```
nornsctl runs list [--agent <id>] [--limit N]     List runs
nornsctl runs show <id>                           Show run details + failure inspector
nornsctl runs events <id> [--json]                Print event log
nornsctl runs retry <id>                          Retry a failed run
nornsctl runs reply <id> "<answer>"               Answer a run waiting on a question
nornsctl runs tail <id>                           Stream events in real-time
```

### Triggers

```
nornsctl triggers list [--agent <id>]             List cron triggers
nornsctl triggers show <id>                       Show trigger details
nornsctl triggers create --agent <id> --name ... --cron "0 9 * * 5" --message "..."
                                                  Create a trigger (add --conversation-key
                                                  for persistent history across firings)
nornsctl triggers update <id> --cron ...          Update a trigger
nornsctl triggers enable <id>                     Enable a trigger
nornsctl triggers disable <id>                    Disable a trigger
nornsctl triggers fire <id>                       Fire now, outside the schedule
nornsctl triggers delete <id>                     Delete a trigger
```

### Webhooks

```
nornsctl hooks list                               List inbound webhooks
nornsctl hooks create --agent <id> --name ...     Create a webhook; prints its delivery URL
         [--message-path Body] [--conversation-key-path From]
         [--signature github|stripe|slack --signing-secret ...]
nornsctl hooks show <id>                          Show webhook details + URL
nornsctl hooks update <id> ...                    Update a webhook
nornsctl hooks enable|disable <id>                Toggle a webhook
nornsctl hooks delete <id>                        Delete a webhook
```

### Workers

```
nornsctl workers list [--json]                    Connected workers, then declared serverless workers asleep
```

### Gards

```
nornsctl gards list                               List gards (worker execution contexts)
nornsctl gards create [--name N] [--template T]   Create a gard; prints its claim token once
nornsctl gards inspect <id>                       Show gard details and ports
nornsctl gards ports <id>                         List a gard's registered ports
nornsctl gards destroy <id> [--force]             Destroy a gard (kicks its worker)
```

### Conversations

```
nornsctl conversations list <agent_id>            List conversations
nornsctl conversations show <agent_id> <key>      Show conversation details
nornsctl conversations delete <agent_id> <key>    Delete a conversation
```

## Configuration

```bash
export NORNS_URL=http://localhost:4000
export NORNS_API_KEY=nrn_...
```

Or via flags: `nornsctl --url http://... --api-key nrn_... agents list`

## License

MIT
