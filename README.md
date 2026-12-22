# MCP server for Open Build Service
This project aims to offer a MCP service for the [Open Build Service](https://openbuildservice.org/) (OBS). The Model Context Protocol (MCP) is an open-source framework designed to standardize how artificial intelligence systems, such as large language models (LLMs), connect and share data with external tools and data sources.

An example conversation is [here](example.md)

>[!NOTE]
>The project is in a very early stage, so things may break.

>[!CAUTION]
>It uses the credentials found in your configuration and keyring if not configured per command line in another way!

## Building

Build the project with
```
  go build .
```

## Usage

Start a server with

```
go run osc-mcp.go --http localhost:8666 --workdir /tmp/mcp/osc-mcp/ --clean-workdir

```
which uses preset temporary working directory.

You can now use `gemini-cli` or `mcphost` to access this server

## Reference prompts

Following prompts can be used and give you an example of what this tool can do

### Self packaging

```
Check at first https://github.com/openSUSE/osc-mcp online for the actual version and used language. Then package it as osc-mcp in home:mslacken:ml. Download the source via a service and make sure that files are                
correctly included in the spec file.                                                                                    
Build the package to confirm success. Between builds, check if services correctly donwloaded. If a download fails check online in the github repo if the version is correct.
After success commit the package.
```

You can see the result at [science:machinelearning:mcp/osc-mcp](https://build.opensuse.org/package/show/science:machinelearning:mcp/osc-mcp)

### [gemini-cli](https://github.com/google-gemini/gemini-cli)

Add the following configuration to `~/.gemini/settings.json`
```
  "mcpServers": {
    "osc-mcp": {
      "httpUrl": "http://localhost:8666"
    }
  },
  "include-directories": ["/tmp/mcp/osc-mcp" ]
  
```
and change to preset temporary directory `/tmp/mcp` as then `gemini-cli` can modify checked out sources.

```
  cd /tmp/mcp
  npx https://github.com/google-gemini/gemini-cli
```

Check the [example](example.md) for how a conversation looks like.

### [mcphost](https://github.com/f/mcptools)

Create a configuration file `~/.mcphost.yml` and add the following lines to add the server
```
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
With that configuration `mcphost` will
* connect to a local ollama instance
* use the `mistral-small3.2:24b` model
* access to the internet to check for updates
* access /tmp/mcp and ${WORK_DIR} or /tmp

>[!NOTE]
> `mcphost` will run the tools without prior confirmation

# Available tools for the LLM

- **search_bundle**: Search bundles on remote OBS instance or local bundles.
- **list_source_files**: List source files of given bundle in local or remote location.
- **branch_bundle**: Branch a bundle and check it out as a local bundle (checks out an existing branch if it already exists).
- **run_build**: Build a source bundle locally. Supports choosing distribution, architecture, VM type and multibuild flavor; the build log is parsed and returned structured.
- **run_services**: Run OBS source services (e.g. `download_files`, `go_modules`) on a project and bundle.
- **get_project_meta**: Get the metadata of a project, including its sub-projects.
- **set_project_meta**: Set the metadata for the project, creating it if it does not exist.

- **create**: Create a new local bundle, optionally generating a spec file for a given flavor and a `_service` file from templates.
- **checkout_bundle**: Checkout a package from the online repository.
- **get_build_log**: Get the remote or local build log of a package.
- **search_packages**: Search the available packages for a remote repository.
- **commit**: Commit changed files; updates or creates the corresponding `.changes` file when a spec file is staged.
- **replace_file**: Replace or create a file in a checked out bundle. Confined to the workdir via `os.Root`.

- **list_requests**: List submit requests filtered by user, group, project, package, state, review state, type, ids or a combination of these.
- **get_request**: Get a single request by its ID, including the full history and a structured diff of the changes.
- **list_archive_files**: List the content of an archive (cpio, tar.gz, tar.bz2, tar.xz, zip).
- **extract_archive_files**: Extract files from a cpio, tar.gz, tar.bz2, tar.xz or zip archive.

Use `--list-tools` to print the available tools and `--enabled-tools` to restrict the server to a subset of them:

```
go run osc-mcp.go --http localhost:8666 --enabled-tools search_bundle,branch_bundle,commit
```

# Prompts and resources

The server also exposes MCP prompts and resources:

- **Prompts**: `basic_information` (how bundles, projects and checkouts work in OBS), `package_missing` (what to do when a build fails because of a missing package) and `service_usage` (how `_service` files work).
- **Resources**: `SPDX` (list of SPDX license identifiers usable as `License:` values) and `spec/<flavor>` resources which provide best-practice RPM spec file templates for the flavors defined in `data/defaults.yaml`.

The defaults (repositories, copyright header, spec and service templates) are embedded from `data/defaults.yaml` and can be overridden with `~/.config/osc-mcp/defaults.yaml`, `/etc/osc-mcp/defaults.yaml` or `/usr/etc/osc-mcp/defaults.yaml`.

# Authentication

The server uses the credentials of your OBS account. Credentials are resolved in the following order:

1. **Command line / environment**: `--user`, `--password` or `--password-file` (or the environment variables `OSC_MCP_USER`, `OSC_MCP_PASSWORD`, `OSC_MCP_PASSWORD_FILE`) overwrite everything. `--password-file` reads the password from the given file, which is useful in containers and CI.
2. **osc config file**: `~/.config/osc/oscrc`, `~/.oscrc` or `./.oscrc` (first found wins). The `[general]` section provides the `apiurl`, the section for the API provides `user` and `pass`. Obfuscated passwords stored by osc (the deprecated `passx` option, or `pass` when `credentials_mgr_class` is `osc.credentials.ObfuscatedConfigFileCredentialsManager`) are decoded automatically.
3. **Kernel keyring (keyutils)**: if no password is found in the config file, the session keyring is searched for a named keyring `osc_credentials` with keys named `<apiaddr>:<user>`.
4. **D-Bus secret service**: as a final fallback the desktop keyring (e.g. GNOME Keyring or KWallet) is searched for an item whose `service` attribute matches the API domain.

Additional notes:

- All flags can also be set via environment variables with the `OSC_MCP_` prefix, e.g. `OSC_MCP_API`, `OSC_MCP_WORKDIR`, `OSC_MCP_HTTP` or `OSC_MCP_LOGFILE`.
- The API address defaults to `api.opensuse.org`, can be taken from the osc config file or set with `--api` / `OSC_MCP_API`.
- The email address used for commits is taken from `--email` / `OSC_MCP_EMAIL` or from `user.email` in `~/.gitconfig`.
- Use `--print-creds` to print the resolved credentials and exit; this is handy to verify which credentials the server will use.

For containers, pass the credentials via environment variables:

```
docker run -e OSC_MCP_USER=myuser -e OSC_MCP_PASSWORD_FILE=/run/secrets/osc-pass ...
```

# Useful tools

## [mctool](https://github.com/f/mcptools)

This program can be used to check the available tools.


# Logging

The MCP server includes comprehensive logging to help monitor operations and troubleshoot issues.

## Log Levels

Use the following flags to control logging verbosity:

- **Default (Warn)**: Only warnings and errors are logged
- **`-v` or `--verbose`**: Enable info-level logging for important operational events
- **`-d` or `--debug`**: Enable debug-level logging for detailed diagnostic information

## Log Output Options

### Standard Output (stderr)
By default, logs are written to stderr:
```bash
go run osc-mcp.go -v
```

### File Output
Direct logs to a file for persistent logging:
```bash
go run osc-mcp.go -v --logfile /var/log/osc-mcp.log
```

### JSON Format
For machine-readable logs (useful for log aggregation systems):
```bash
go run osc-mcp.go -v --log-json
```

JSON logging can be combined with file output:
```bash
go run osc-mcp.go -v --log-json --logfile /var/log/osc-mcp.json
```

## What Gets Logged

- **Info level** (`-v`): Major operations like builds, commits, checkouts, file uploads, and their durations
- **Debug level** (`-d`): API requests/responses, command execution details, file operations, and internal state
- **Warn level** (default): Non-fatal issues like missing configs or failed progress notifications
- **Error level** (always): Fatal errors with full context

## Example Usage

Monitor build operations with timing information:
```bash
go run osc-mcp.go -v --http localhost:8666 --workdir /tmp/mcp/osc-mcp/
```

Full debugging with JSON output to a file:
```bash
go run osc-mcp.go -d --log-json --logfile debug.json --http localhost:8666
```

# Other functionality

For all options use

```
go run osc-mcp.go --help
```

All options can also be set via environment variables using the `OSC_MCP_` prefix, e.g. `OSC_MCP_API`, `OSC_MCP_USER`, `OSC_MCP_WORKDIR` or `OSC_MCP_HTTP`.

This project includes a parser for a build log and can output some more structured information. It can be built with
```
  go build -o parse_log ./tools/parse_log
```
and be used like
```
  osc lbl | parse_log
```
which analyzes/parses the last build log. It supports filtering with `--match`/`--exclude` regular expressions, `--json` output and controlling how many lines of succeeded phases are printed.
The parser can also retrieve remote build logs with
```
  parse_log -k dolly -p home:mslacken:p
```

# Standalone Tools

## write-report

This project also includes a standalone `write-report` tool. It provides a `write_report` function to an LLM that can be used to write content to a file where the file name and maximal file size is controlled at the startup of the server.

It can be built with
```
  go build -o write-report ./tools/write-report
```
and be used like
```
  ./write-report --http localhost:8667 --file <path-to-file>
```
This will start a server on port 8667 and the `write_report` tool will write to the specified file. The file can be appended to or overwritten (`--overwrite`) and its maximal size is controlled with `--max-size` (in kilobytes).

# Running in a container

The project ships a `Dockerfile` which builds the server on openSUSE Tumbleweed and adds `osc` and the `build` tools to the runtime image:

```
docker build -t osc-mcp .
docker run --rm -p 8666:8666 \
  -e OSC_MCP_USER=myuser \
  -e OSC_MCP_PASSWORD_FILE=/run/secrets/osc-pass \
  -v osc-mcp-workdir:/workspace \
  osc-mcp
```

Credentials are passed via the environment variables described in the [Authentication](#authentication) section. There is also a `Dockerfile.obs` which installs the packaged `mcp-server-osc` RPM from the OBS build instead of compiling from source.
