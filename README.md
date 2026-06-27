# tvm - Tiny Tool Version Manager

`tvm` is a small Go CLI for managing developer tool versions in a venv-like way.
It is intentionally simple and uses only the Go standard library.

Current status:

- shell activation works through shell hooks
- local `./tvm.toml` works
- user-wide `~/.tvm/config.toml` works
- `node`, `java`, `maven`, `gradle` providers are registered
- `node`, `java`, `maven`, and `gradle` install from official binary archives with checksum verification
- Maven installs use Maven Central `.sha512` verification by default. If an older Maven version has no published SHA-512 checksum but has `.sha1`, tvm warns and asks before using SHA-1.
- `node` is one JS toolchain: `node`, `npm`, `npx`, and corepack-managed `pnpm`/`yarn` come from the active Node install
- Node activation sets a per-version npm prefix and pnpm home so global JS CLIs stay attached to the active Node version
- `java` installs Temurin JDK builds through the Adoptium API and sets `JAVA_HOME`
- `tvm shell --config PATH` can activate a config file outside the current directory
- `TVM_*` variables are set automatically during activation

## Commands

```bash
tvm help
tvm help install
tvm help shell
tvm init
tvm add node@20 java@21 maven@3.9.6
tvm add java@none
tvm default node@20 java@21
tvm shell
tvm shell --config ./some/path/tvm.toml
tvm shell node@20 java@21
tvm shell none
tvm install
tvm install --config ./some/path/tvm.toml
tvm install node@20
tvm plan node@20-lts java@lts maven@3.9 gradle@8
tvm ls
tvm ls-remote node@20
tvm ls-remote java@lts
tvm current
tvm config
```

## One-time shell setup

### Bash / Linux

Add this to `~/.bashrc`:

```bash
eval "$(tvm hook bash)"
```

Reload:

```bash
source ~/.bashrc
```

### Git Bash on Windows

Add this to `~/.bashrc` or `~/.bash_profile`:

```bash
eval "$(tvm hook git-bash)"
```

Restart Git Bash.

### PowerShell

Open profile:

```powershell
notepad $PROFILE
```

Add:

```powershell
Invoke-Expression (& tvm hook powershell | Out-String)
```

Restart PowerShell.

## Workflow

### Temporary versions without config

```bash
tvm shell node@20 java@21
node -v
npm -v
pnpm -v
yarn -v
java -version
```

This does not write any file. It only changes the current terminal session.
For Node, short versions such as `node@20` are resolved during install to a concrete release, for example `20.x.y`.
Activation then uses the resolved install directory so JS commands do not mix with another Node version.
For global JS CLIs, `NPM_CONFIG_PREFIX` points at the active Node install and `PNPM_HOME` points at that install's pnpm home.
If `PREFIX`, `NPM_CONFIG_PREFIX`, or an `.npmrc` `prefix`/`globalconfig` setting can override this, tvm prints a warning during activation.

### Project config

```bash
cd my-project
tvm init
tvm add node@20 java@21 maven@3.9.6
tvm plan
tvm shell
```

`tvm shell` reads only `./tvm.toml`. It does not search parent directories.

`tvm plan` uses the same config and version resolution as `tvm install`, but only prints the resolved version, target directory, download URL, and checksum URL. It does not download or write an install directory.

### Remote versions

```bash
tvm ls-remote node
tvm ls-remote node@20
tvm ls-remote node@lts
tvm ls-remote java
tvm ls-remote java@lts
tvm ls-remote maven@3.9
tvm ls-remote gradle@8
```

Use `ls-remote` to browse upstream versions, then `plan` to inspect the exact archive that would be downloaded.

### Config from an explicit path

```bash
tvm shell --config /path/to/project/tvm.toml
tvm shell -c /path/to/project
```

If `--config` receives a directory, `tvm` uses `tvm.toml` inside that directory.
The config directory becomes `TVM_PROJECT`.

### Default versions

```bash
tvm default java@21 node@20
tvm default java@none
tvm default none
```

This writes:

```text
~/.tvm/config.toml
```

The shell hook automatically applies default versions when a new terminal starts.
You can disable this by setting `TVM_AUTO_DEFAULT=0` before loading the hook.
Use `tool@none` to remove one default tool, or `default none` to leave no default tools selected.

Tool installations are shared under `~/.tvm/installs`, but the selected version is contextual:

```text
project config or explicit tvm shell args > default config > none
```

Only one version per tool is active in a shell. `tvm ls` marks the active version with `>` and the default version with `(default)`. If no version is active, no version is marked active.

## Directory layout

```text
~/.tvm/
  config.toml
  installs/
    node/20.20.1/
    java/21.0.11/
    maven/3.9.6/
  cache/
    plans/
```

Installed versions can include `.tvm-install.json` with requested version, resolved version, and install timestamp.
Version selectors are resolved during install or plan from official upstream metadata; tvm does not create persistent version mapping files.

Examples:

```bash
tvm plan node@latest
tvm plan node@lts
tvm plan node@20-lts
tvm plan node@lts/iron
tvm plan java@latest
tvm plan java@lts
tvm plan java@21
tvm plan maven@latest
tvm plan maven@3
tvm plan maven@3.9
tvm plan gradle@latest
tvm plan gradle@8
```

Exact versions are still accepted:

```bash
tvm install node@20.20.1
tvm install java@11.0.28
tvm install maven@3.9.6
tvm install gradle@8.8
```

Local project config:

```text
project/
  tvm.toml
```

## Code layout

```text
cmd/tvm/                 CLI binary entry point
internal/cli/            top-level command parsing and dispatch
internal/actions/        one action per command, with command-specific logic
internal/core/           shared application core: context, config resolution, registry setup
internal/environment/    shell-neutral environment activation model
internal/shellx/         rendering, escaping, and path conversion for Bash, Git Bash, and PowerShell
internal/dependencies/   dependency provider contract and shared install helpers
internal/dependencies/node/
internal/dependencies/java/
internal/dependencies/maven/
internal/dependencies/gradle/
                         tool-specific provider logic
internal/config/         minimal tvm.toml parser/writer
internal/spec/           tool spec parsing, e.g. node@20
internal/store/          ~/.tvm directory layout helpers
internal/stringx/        small generic string collection helpers
```

Provider folders use consistent phases:

```text
provider.go   provider identity, env, and thin interface wiring
download/     archive URL, archive type, checksum sources
setup/        post-extract setup and installed tool verification
remote/       ls-remote upstream listing logic
```

## Config format

`tvm` intentionally supports a small TOML subset:

```toml
[tools]
node = "20"
java = "21"
maven = "3.9.6"

[env]
APP_ENV = "local"
JAVA_OPTS = "-Xms512m -Xmx2g"
```

`tvm` sets its own technical variables automatically:

- `TVM_ACTIVE`
- `TVM_HOME`
- `TVM_PROJECT`
- `TVM_SOURCE`

Use `[env]` only for your project/application variables.

## Adding a new tool provider

A tool provider lives in `internal/dependencies/<tool>` and implements this interface:

```go
type Provider interface {
    Name() string
    BinDirs(installDir string) []string
    Env(installDir string) map[string]string
    Install(ctx InstallContext) error
    Plan(ctx InstallContext) []string
}
```

Example: to add `go` support:

1. Create `internal/dependencies/go/provider.go`.
2. Implement `GoProvider`.
3. Register it in `DefaultRegistry()` in `internal/core/core.go`.
4. Reuse `dependencies.InstallArchive` when the tool is distributed as a binary archive.

Minimal provider skeleton:

```go
package go

import (
    "fmt"
    "path/filepath"
)

type GoProvider struct{}

func (GoProvider) Name() string { return "go" }

func (GoProvider) BinDirs(installDir string) []string {
    return []string{filepath.Join(installDir, "bin")}
}

func (GoProvider) Env(installDir string) map[string]string {
    return map[string]string{"GOROOT": installDir}
}

func (p GoProvider) Plan(ctx InstallContext) []string {
    return []string{
        fmt.Sprintf("tool: %s", ctx.ToolName),
        fmt.Sprintf("version: %s", ctx.Version),
        fmt.Sprintf("target: %s", ctx.InstallDir),
        "source: https://go.dev/dl/",
        "install: download once, verify checksum, strip top-level directory, extract into target",
    }
}

func (p GoProvider) Install(ctx InstallContext) error {
    return InstallArchive(ctx, p.downloadSpec(ctx))
}
```

Then register it:

```go
func DefaultRegistry() *Registry {
    r := NewRegistry()
    r.Register(NodeProvider{})
    r.Register(JavaProvider{})
    r.Register(MavenProvider{})
    r.Register(GradleProvider{})
    r.Register(GoProvider{})
    return r
}
```

## Installation flow

Archive-based providers should follow the same flow:

1. Resolve archive URL for version/os/arch.
2. Download archive once into `~/.tvm/cache`.
3. Verify checksum/signature.
4. Extract into temporary directory.
5. Move atomically into `~/.tvm/installs/<tool>/<version>`.
6. Write metadata file, for example `.tvm-meta.json`.
7. Never overwrite an existing version without explicit reinstall command.

Keep provider-specific logic inside the provider file. The rest of the app only needs the `Provider` interface.
