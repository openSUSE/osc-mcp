# MCP server for the Open Build Service

This project provides an MCP server for the [Open Build Service](https://openbuildservice.org/) (OBS). The Model Context Protocol (MCP) is an open standard that defines how AI systems, such as large language models (LLMs), connect to external tools and data sources.

An example conversation can be found [here](example.md).

>[!NOTE]
>The project is at a very early stage, so things may break.

>[!CAUTION]
>Unless credentials are configured on the command line or via environment variables, the server uses the credentials found in your osc configuration and keyring!

## Building

Build the project with:

```bash
go build .
```

## Usage

Start the server with streamable HTTP:

```bash
go run osc-mcp.go --http localhost:8666 --workdir /tmp/mcp/osc-mcp/ --clean-workdir
```

This uses a preset temporary working directory, which is cleaned on startup.

Without `--http`, the server communicates via stdin/stdout (stdio), so a harness can start it directly as a subprocess:

```bash
go run osc-mcp.go --workdir /tmp/mcp/osc-mcp/
```

You can now access the server with an MCP client such as `gemini-cli` or `mcphost`.

## Reference prompts

The following prompts show what this tool can do.

### Self packaging

```
Check https://github.com/openSUSE/osc-mcp online for the current version and the language used. Then package it as osc-mcp in home:mslacken:ml. Download the source via a service and make sure that the files are
correctly included in the spec file.
Build the package to confirm success. Between builds, check whether the services downloaded correctly. If a download fails, check online in the GitHub repository whether the version is correct.
After success, commit the package.
```

You can see the result at [science:machinelearning:mcp/osc-mcp](https://build.opensuse.org/package/show/science:machinelearning:mcp/osc-mcp).

### [gemini-cli](https://github.com/google-gemini/gemini-cli)

Add the following configuration to `~/.gemini/settings.json`:

```json
  "mcpServers": {
    "osc-mcp": {
      "httpUrl": "http://localhost:8666"
    }
  },
  "include-directories": ["/tmp/mcp/osc-mcp"]
```

Then change to the preset temporary directory `/tmp/mcp`, so that `gemini-cli` can modify the checked out sources:

```bash
cd /tmp/mcp
npx https://github.com/google-gemini/gemini-cli
```

See the [example](example.md) for what a conversation looks like.

### [mcphost](https://github.com/mark3labs/mcphost)

Create the configuration file `~/.mcphost.yml` with the following content to add the server:

```yaml
model: "ollama:mistral-small3.2:24b"
provider-url: "http://localhost:11434"
mcpServers:
  osc-mcp:
    type: "remote"
    url: "http://localhost:8666"
  fs:
    name: "fs"
    type: "builtin"
    options:
      allowed_directories:
        - ${env://WORK_DIR:-/tmp}
        - /tmp/mcp
  web-fetcher:
    type: "builtin"
    name: "http"
```

With this configuration, `mcphost` will
* connect to a local ollama instance,
* use the `mistral-small3.2:24b` model,
* have access to the internet to check for updates,
* have access to `/tmp/mcp` and `${WORK_DIR}` (or `/tmp`).

>[!NOTE]
> `mcphost` runs the tools without asking for confirmation.

# Available tools for the LLM

- **search_bundle**: Search bundles on the remote OBS instance or local bundles.
- **list_source_files**: List the source files of a bundle in a local or remote location.
- **branch_bundle**: Branch a bundle and check it out as a local bundle (checks out an existing branch if it already exists).
- **run_build**: Build a source bundle locally. Supports choosing the distribution, architecture, VM type and multibuild flavor; the build log is parsed and returned in a structured form.
- **run_services**: Run OBS source services (e.g. `download_files`, `go_modules`) on a project and bundle.
- **get_project_meta**: Get the metadata of a project, including its subprojects.
- **set_project_meta**: Set the metadata of a project, creating the project if it does not exist.
- **create**: Create a new local bundle, optionally generating a spec file for a given flavor and a `_service` file from templates.
- **checkout_bundle**: Check out a package from the online repository.
- **get_build_log**: Get the remote or local build log of a package.
- **search_packages**: Search the available packages of a remote repository.
- **commit**: Commit changed files; updates or creates the corresponding `.changes` file when a spec file is staged.
- **replace_file**: Replace or create a file in a checked out bundle.
- **list_requests**: List requests filtered by user, group, project, package, state, review state, type, IDs or a combination of these.
- **get_request**: Get a single request by its ID, including the full history and a structured diff of the changes.
- **list_archive_files**: List the content of an archive (cpio, tar.gz, tar.bz2, tar.xz, zip).
- **extract_archive_files**: Extract files from a cpio, tar.gz, tar.bz2, tar.xz or zip archive.

Use `--list-tools` to print the available tools and `--enabled-tools` to restrict the server to a subset of them:

```bash
go run osc-mcp.go --http localhost:8666 --enabled-tools search_bundle,branch_bundle,commit
```

## Working directory confinement

All local file access of the tools is confined to the working directory (`--workdir`, default `/tmp/osc-mcp`). Project, package, file and directory names passed by the LLM are opened via Go's `os.Root`, so paths containing `..`, absolute paths outside of the working directory, and symlinks pointing out of it are refused. This applies to `list_source_files` (local), `commit`, `run_build`, `run_services`, `branch_bundle`, `create` and `replace_file`. A relative `directory` argument, e.g. for `commit`, is interpreted relative to the working directory.

# Prompts and resources

The server also exposes MCP prompts and resources:

- **Prompts**: `basic_information` (how bundles, projects and checkouts work in OBS), `package_missing` (what to do when a build fails because of a missing package) and `service_usage` (how `_service` files work).
- **Resources**: `SPDX` (list of SPDX license identifiers that can be used as `License:` values) and `spec/<flavor>` resources, which provide best-practice RPM spec file templates for the flavors defined in `data/defaults.yaml`.

The defaults (repositories, copyright header, spec and service templates) are embedded from `data/defaults.yaml` and can be overridden with `~/.config/osc-mcp/defaults.yaml`, `/etc/osc-mcp/defaults.yaml` or `/usr/etc/osc-mcp/defaults.yaml`.

# Authentication

The server uses the credentials of your OBS account. Credentials are resolved in the following order:

1. **Command line / environment**: `--user`, `--password` or `--password-file` (or the environment variables `OSC_MCP_USER`, `OSC_MCP_PASSWORD`, `OSC_MCP_PASSWORD_FILE`) override everything else. `--password-file` reads the password from the given file, which is useful in containers and CI.
2. **osc config file**: `~/.config/osc/oscrc`, `~/.oscrc` or `./.oscrc` (the first one found wins). The `[general]` section provides the `apiurl`, and the section for the API provides `user` and `pass`. Obfuscated passwords stored by osc (the deprecated `passx` option, or `pass` when `credentials_mgr_class` is `osc.credentials.ObfuscatedConfigFileCredentialsManager`) are decoded automatically.
3. **Kernel keyring (keyutils)**: if no password is found in the config file, the session keyring is searched for a named keyring `osc_credentials` with keys named `<apiaddr>:<user>`.
4. **D-Bus secret service**: as a last resort, the desktop keyring (e.g. GNOME Keyring or KWallet) is searched for an item whose `service` attribute matches the API domain.

Additional notes:

- The API address defaults to `api.opensuse.org`. It can be taken from the osc config file or set with `--api` / `OSC_MCP_API`.
- The email address used for commits is taken from `--email` / `OSC_MCP_EMAIL` or from `user.email` in `~/.gitconfig`.
- Use `--print-creds` to print the resolved credentials and exit. This is handy to verify which credentials the server will use.
- Avoid `--password` on the command line, as it is visible in the process list; prefer `--password-file`.

For containers, pass the credentials via environment variables:

```bash
docker run -e OSC_MCP_USER=myuser -e OSC_MCP_PASSWORD_FILE=/run/secrets/osc-pass ...
```

## Running in a sandboxed harness

When the server is started via stdio by a harness such as Claude Code or opencode, keep in mind that the agent of the harness usually runs as the same user as the server. The working directory confinement prevents the tools from returning files outside the working directory, but it does not protect credentials that the agent can read by other means. To avoid leaking the credentials:

- Do not put the password into the `env` section of the harness' MCP configuration, as the agent can read that file and `/proc/<pid>/environ` of the server.
- Deny the agent access to `~/.config/osc/oscrc`, `~/.oscrc`, the kernel keyring (`keyctl`) and the secret service (`secret-tool`).
- Be aware that for `osc` subcommands (`run_build`, `run_services`, `checkout_bundle`, `commit`) the server writes a temporary osc configuration containing the password to `$TMPDIR/osc-config-*` while the command runs.
- Do not run the server with `-d` when its log is readable by the agent, as debug logging includes the temporary osc configuration.
- For the strongest isolation, run the server as a different user or in a container, e.g. with `podman run -i --rm -e OSC_MCP_HTTP= ...` as the stdio command (the empty `OSC_MCP_HTTP` overrides the HTTP default of the image), so that the agent cannot access the credentials at all.

# Useful tools

## [mcptools](https://github.com/f/mcptools)

This program can be used to inspect the available tools of the server.

# Logging

The MCP server provides comprehensive logging to help monitor operations and troubleshoot issues.

## Log levels

Use the following flags to control the logging verbosity:

- **Default (warn)**: Only warnings and errors are logged.
- **`-v` or `--verbose`**: Enable info-level logging for important operational events.
- **`-d` or `--debug`**: Enable debug-level logging for detailed diagnostic information.

## Log output options

### Standard error

By default, logs are written to stderr:

```bash
go run osc-mcp.go -v
```

### File output

Write logs to a file for persistent logging:

```bash
go run osc-mcp.go -v --logfile /var/log/osc-mcp.log
```

### JSON format

For machine-readable logs (useful for log aggregation systems):

```bash
go run osc-mcp.go -v --log-json
```

JSON logging can be combined with file output:

```bash
go run osc-mcp.go -v --log-json --logfile /var/log/osc-mcp.json
```

## What gets logged

- **Info level** (`-v`): Major operations like builds, commits, checkouts and file uploads, including their durations.
- **Debug level** (`-d`): API requests and responses, command execution details, file operations and internal state.
- **Warn level** (default): Non-fatal issues like missing configuration or failed progress notifications.
- **Error level** (always): Fatal errors with full context.

## Example usage

Monitor build operations with timing information:

```bash
go run osc-mcp.go -v --http localhost:8666 --workdir /tmp/mcp/osc-mcp/
```

Full debugging with JSON output to a file:

```bash
go run osc-mcp.go -d --log-json --logfile debug.json --http localhost:8666
```

# Other functionality

For all options, use:

```bash
go run osc-mcp.go --help
```

All options can also be set via environment variables using the `OSC_MCP_` prefix, e.g. `OSC_MCP_API`, `OSC_MCP_USER`, `OSC_MCP_WORKDIR`, `OSC_MCP_HTTP` or `OSC_MCP_LOGFILE`.

This project includes a parser for build logs, which outputs more structured information. It can be built with:

```bash
go build -o parse_log ./tools/parse_log
```

and used like this:

```bash
osc lbl | parse_log
```

This analyzes the last build log. It supports filtering with `--match`/`--exclude` regular expressions, `--json` output, and controlling how many lines of succeeded phases are printed.
The parser can also retrieve remote build logs with:

```bash
parse_log -k dolly -p home:mslacken:p
```

# Standalone tools

## write-report

This project also includes the standalone `write-report` tool. It provides a `write_report` function to an LLM, which writes content to a file whose name and maximum size are set when the server is started.

It can be built with:

```bash
go build -o write-report ./tools/write-report
```

and used like this:

```bash
./write-report --http localhost:8667 --file <path-to-file>
```

This starts a server on port 8667, and the `write_report` tool writes to the specified file. The file can be appended to or overwritten (`--overwrite`), and its maximum size is controlled with `--max-size` (in kilobytes).

# Running in a container

The project ships a `Dockerfile`, which builds the server on openSUSE Tumbleweed and adds `osc` and the `build` tools to the runtime image:

```bash
docker build -t osc-mcp .
docker run --rm -p 8666:8666 \
  -e OSC_MCP_USER=myuser \
  -e OSC_MCP_PASSWORD_FILE=/run/secrets/osc-pass \
  -v osc-mcp-workdir:/workspace \
  osc-mcp
```

Credentials are passed via the environment variables described in the [Authentication](#authentication) section. There is also a `Dockerfile.obs`, which installs the packaged `mcp-server-osc` RPM from the OBS build instead of compiling from source.
