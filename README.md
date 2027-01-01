<p align="center">
  <img src="docs/images/slate-logo.svg" alt="Slate — Wipe it clean." width="360">
</p>

[![license](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![docker](https://img.shields.io/badge/runs_in-Docker-green)
![language](https://img.shields.io/badge/language-Go_1.27.5-blue)
![version](https://img.shields.io/github/v/tag/Miklakapi/slate)

A small self-hosted to-do list, written in Go.

**Slate keeps all your tasks in one place, from household chores to project backlogs, and lets your AI assistant read, add and tick them when you ask it to.**

It is not a calendar or a project manager: there are no due dates, reminders, priorities, tags or boards. You write things down, tick them off and wipe the slate clean.

<p align="center">
  <img src="docs/images/dashboard.png" alt="Dashboard with sample data">
</p>

## Documentation

- [Installation](docs/installation.md)
- [Configuration](docs/configuration.md)

## Features

- Your own spaces, for example Work, Coding and Home
- To-dos with a description and one level of subtasks
- Dashboard with starred, recently added and recently changed to-dos
- Drag to reorder, or to move a to-do to another space
- Done to-dos stay in sight until you wipe them into the archive
- Archive with search, from which a to-do can be restored
- Open pages update by themselves
- Users who share the to-dos, each with their own stars
- Login with a block after failed attempts, and a list of the logged in devices
- Optional two-step login with codes from an authenticator app (TOTP)
- MCP server for AI assistants, which cannot edit, archive or delete
- Logs to Grafana Loki
- Layout for phones and desktops, which can be added to the home screen
- One SQLite file, and a YAML file only if you need one

<p align="center">
  <img src="docs/images/space.png" alt="A space with an open to-do">
</p>

## Technologies

- Go 1.27.5
- SQLite
- Lit, without a build step
- Model Context Protocol
