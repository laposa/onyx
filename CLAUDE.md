# Rules for Claude Code

Current work in this repository is onyx-go, the Go rewrite of PHP Onyx, in `app-go/`.

## Where to work

- Create, edit and delete files only inside `app-go/`.
- Everything else in this repository (the PHP Onyx code) and all other projects on this
  machine are read-only. Read them for reference, but do not change them, including through
  shell commands, formatters or generators.
- If a task seems to need a change outside `app-go/`, stop and ask first.

## Secrets and private data

- When looking at other projects, do not read `.env` files, passwords, keys, tokens or other
  credentials. Exclude those files from searches too.
- Committed templates without real values, such as `.env.example`, are fine to read.
- If a task needs private or secret data, including database dumps with personal data, ask
  first. Say what is needed and why, and wait for approval.
- If a secret turns up by accident, do not repeat it in replies, files, commits or commands.
