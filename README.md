# Workflows

A Go project demonstrating Temporal workflows with a simple hello world example.

## Project Structure

- `starter/`: Contains the starter application that initiates workflows
  - `main.go`: Starts the "hello-world" workflow with Temporal SDK client

- `worker/`: Contains the worker application that executes workflows
  - `main.go`: Registers and runs the workflow and activity handlers on the "hello-world" task queue

- `workflows/`: Defines the workflow logic
  - `workflow.go`: Implements `HelloWorldWorkflow` and `HelloWorldActivity`

## Dependencies

- Go 1.25.2
- Temporal SDK (go.temporal.io/sdk v1.38.0)

## Development Environment

Uses [devenv](https://devenv.sh/) for reproducible development environments:

- `devenv.nix`, `devenv.yaml`, `devenv.lock`: Devenv configuration files
- `.envrc`: Environment variables (direnv integration)

## Tasks

Available via [Task](https://taskfile.dev/):

- `task dev`: Start Temporal Server and worker
- `task workflow:start`: Start the workflow
- `task test`: Run tests

## Getting Started

1. Ensure devenv is installed
2. Run `task dev` to start the Temporal server and worker
3. In another terminal, run `task workflow:start` to execute the hello world workflow