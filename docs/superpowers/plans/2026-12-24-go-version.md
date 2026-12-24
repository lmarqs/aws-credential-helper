# Go Version Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** One Go binary that gives Docker, Helm, pnpm, uv, kubectl and Git their temporary AWS passwords, using whatever AWS login the shell has.

**Architecture:** `internal/credential` holds the rules and declares one interface per AWS service. `internal/tools/*` speak each tool's protocol and edit its settings, `internal/aws` implements the interfaces with the AWS SDK, and `cmd/aws-credential-helper` connects them. The binary picks its job from the name it was called with.

**Tech Stack:** Go 1.27.5, `aws-sdk-go-v2`, `go.yaml.in/yaml/v3`, `tidwall/sjson`, `golangci-lint`.

**Spec:** `README.md` (settings, commands and the table of tools), plus the constraints below. `src/aws_credential_helper/` is the reference for behavior the README leaves out; its Docker part is tested, the other four tools are not.

## Global Constraints

- Local only: commit on the local branch, never push, open no pull request.
- This repository is public: no company name, account number, cluster or profile of a real company in any file. Examples use account `123456789012` and `example`.
- Leave `bin/`, `lib/`, `src/`, `test/`, `pyproject.toml` and `uv.lock` alone, and stage files by name.
- Never use the AWS CLI or `aws-vault`, and never sign in. The SDK finds the login; a `profile` in the settings wins over the shell.
- `link` only adds. It never removes or replaces a line, entry or file of the person. If another value is there, it stops and names it.
- Never print the contents of a person's file, a password or a token, except the answer a tool asked for.
- Program names: `aws-credential-helper`, `aws-credential-helper-ecr-docker`, `aws-credential-helper-codeartifact-pnpm`, `aws-credential-helper-codeartifact-uv`, `aws-credential-helper-eks-kubectl`, `aws-credential-helper-codecommit-git`, `docker-credential-aws-credential-helper`. `link uv` adds `keyring`.
- Commands: `link [tool...] [--dry-run]` and `status [tool...]`. `status` only reads settings, prints `linked` or `unlinked`, and exits 0 for both.
- Direct dependencies: `aws-sdk-go-v2` with `config` v1.34.3 and services `ecr` v1.72.3, `codeartifact`, `eks`, `sts` v1.57.3; `aws/smithy-go`; `go.yaml.in/yaml/v3` v3.0.6; `tidwall/sjson` v1.2.12. No CLI framework or test library.
- Errors go to stderr as `aws-credential-helper: <message>` with exit code 1. For Docker they go to stdout, because Docker shows only that.
- Every task ends with `go vet ./...`, `go test ./...` and `mise x golangci-lint@2.15.0 -- golangci-lint run ./...` passing.

## Review Focus

1. A misspelled key in `config.yaml`, such as `profil:`. It must fail and name the key, not silently use another login. (Task 2)
2. Two EKS clusters with the same name in different regions. The name is also the kubectl context, so loading the settings must fail and name the cluster, not pick one. (Task 2)
3. A person's file with no newline at the end. The added line must not join the last one. (Task 6)
4. A tool that is still linked after `config.yaml` was deleted. It must get an error naming the missing file, and Docker must get it on stdout. (Task 5)
5. Git asking without a repository path, because `useHttpPath` is off. It must say so, not send a password that AWS refuses. (Task 9)

## Files

| File | Responsibility |
| --- | --- |
| `go.mod`, `go.sum`, `.golangci.yml` | Dependencies; the import rule |
| `internal/credential/{credential,registry,source}.go` | Types, address rules, interfaces |
| `internal/settings/settings.go` | Reads `config.yaml` |
| `internal/files/files.go` | Reads, backs up and replaces files; finds programs |
| `internal/aws/{aws,ecr,codeartifact,eks,codecommit}.go` | The SDK |
| `internal/fakeaws/fakeaws.go` | Fake AWS server for tests |
| `internal/tools/{docker,pnpm,uv,kubectl,git}/{answer,link}.go` | One tool each |
| `cmd/aws-credential-helper/main.go` | Picks the job, connects the parts |
| `cmd/aws-credential-helper/{harness,docker,pnpm,uv,kubectl,git}_test.go` | Run the built binary |
| `scripts/build.sh` | Builds the binary and links its names |

---

### Task 1: The rules

**Files:**
- Create: `go.mod` (module `github.com/lmarqs/aws-credential-helper`, `go 1.27.5`), `.golangci.yml`, `internal/credential/credential.go`, `internal/credential/registry.go`, `internal/credential/source.go`
- Test: `internal/credential/registry_test.go`

**Interfaces:**
- Produces, in package `credential`:

```go
var ErrNotConfigured = errors.New("not in the settings")

type Secret string // String and GoString return "***"

type Credential struct {
	Username string
	Secret   Secret
	Expires  time.Time // zero when unknown
}

type Registry struct{ Host, Region, Profile string } // ECR or CodeCommit

type Packages struct {
	URL, Host, Domain, Account, Region, Profile string // URL ends in one slash
	Scopes                                      []string
}

type Cluster struct{ Name, Region, Profile string }
type ClusterAddress struct{ ARN, Endpoint, Certificate string }

func NewECR(address, profile string) (Registry, error)
func NewCodeCommit(address, profile string) (Registry, error)
func NewPackages(url string, scopes []string, profile string) (Packages, error)
func HostOf(url string) string // drops the scheme, user, path and outer spaces
func (r Registry) HostName() string
func (p Packages) HostName() string
func Find[E interface{ HostName() string }](entries []E, url string) (E, error) // wraps ErrNotConfigured

type ECR interface { ECR(context.Context, Registry) (Credential, error) }
type CodeArtifact interface { CodeArtifact(context.Context, Packages) (Credential, error) }
type EKS interface { EKS(context.Context, Cluster) (Credential, error) }
type Clusters interface { DescribeCluster(context.Context, Cluster) (ClusterAddress, error) }
type CodeCommit interface { CodeCommit(ctx context.Context, r Registry, path string) (Credential, error) }
```

- [ ] **Step 1: Write the failing tests**

```go
func TestAddresses(t *testing.T) {
	r, err := NewECR("https://123456789012.dkr.ecr.eu-west-1.amazonaws.com/v2/", "p")
	if want := (Registry{"123456789012.dkr.ecr.eu-west-1.amazonaws.com", "eu-west-1", "p"}); err != nil || r != want {
		t.Errorf("got %v, %v", r, err)
	}
	r, err = NewCodeCommit("https://git-codecommit.us-east-1.amazonaws.com", "")
	if err != nil || r.Region != "us-east-1" {
		t.Errorf("got %v, %v", r, err)
	}
	p, err := NewPackages("https://my-org-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private", nil, "")
	if err != nil || p.Domain != "my-org" || p.Account != "123456789012" || p.Region != "us-east-1" || !strings.HasSuffix(p.URL, "/npm/private/") {
		t.Errorf("got %+v, %v", p, err)
	}
	if _, err := NewECR("ghcr.io", ""); err == nil || err.Error() != "ghcr.io is not an ECR registry" {
		t.Errorf("got %v", err)
	}
}

func TestFind(t *testing.T) {
	entries := []Registry{{Host: "a.example"}, {Host: "b.example"}}
	for _, url := range []string{"b.example", "https://user@b.example/x/y\n"} {
		if got, err := Find(entries, url); err != nil || got.Host != "b.example" {
			t.Errorf("%q: got %v, %v", url, got, err)
		}
	}
	if _, err := Find(entries, "xb.example"); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("got %v", err)
	}
}

func TestSecretIsNeverPrinted(t *testing.T) {
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		if text := fmt.Sprintf(format, Credential{Secret: "hidden"}); strings.Contains(text, "hidden") {
			t.Error(format)
		}
	}
}
```

- [ ] **Step 2: Run** `go test ./internal/credential`. Expected: build failure, `undefined: NewECR`.
- [ ] **Step 3: Implement the interface block above.** The three whole-host patterns are the constants `ECR`, `CODEARTIFACT` and `CODECOMMIT` in `src/aws_credential_helper/credential.py`. The other two messages are `<address> is not a CodeArtifact registry` and `<address> is not a CodeCommit address`.
- [ ] **Step 4: Add the import rule in `.golangci.yml`**

```yaml
version: "2"
linters:
  enable: [depguard]
  settings:
    depguard:
      rules:
        credential:
          files: ["**/internal/credential/*.go"]
          deny:
            - pkg: github.com/lmarqs/aws-credential-helper/internal
              desc: credential holds the rules and depends on no other package here
            - pkg: github.com/aws
              desc: credential does not know the AWS SDK
        tools:
          files: ["**/internal/tools/**/*.go"]
          deny:
            - pkg: github.com/lmarqs/aws-credential-helper/internal/aws
              desc: tools use the interfaces in internal/credential
            - pkg: github.com/lmarqs/aws-credential-helper/internal/tools
              desc: tools do not import each other
```

- [ ] **Step 5: Run the three checks.** Expected: all pass.
- [ ] **Step 6: Commit** `go.mod .golangci.yml internal/credential` as `feat: add the credential rules in Go`.

### Task 2: Settings

**Files:**
- Create: `internal/settings/settings.go`
- Test: `internal/settings/settings_test.go`

**Interfaces:**
- Consumes: Task 1's constructors and types.
- Produces, in package `settings`:

```go
type Settings struct {
	ECR        []credential.Registry
	NPM, PyPI  []credential.Packages // split by "/npm/" and "/pypi/" in the URL
	EKS        []credential.Cluster
	CodeCommit []credential.Registry
}
func Path() (string, error)
func Load() (Settings, error)
```

- [ ] **Step 1: Write the failing tests.** Each writes `config.yaml` in `t.TempDir()` and points `AWS_CREDENTIAL_HELPER_CONFIG` at it.

| Test | Input | Assertion |
| --- | --- | --- |
| `TestLoad` | The YAML example in `README.md` | One entry in each of the five lists, all with `Profile == "my-profile"`; no scopes |
| `TestProfileAndSectionsAreOptional` | `ecr` only, with no `profile` | `ECR[0].Profile == ""`, the other lists empty |
| `TestMisspelledKey` | An `ecr` entry with `profil: x` | Error contains the file path and `profil` |
| `TestSameClusterNameTwice` | `example-dev` in `us-east-1` and `us-east-2` | Error contains `example-dev` |
| `TestIncompleteCluster` | An `eks` entry with no `region` | Error contains `region` |
| `TestCodeArtifactFormat` | A `/maven/private/` address | Error contains `/npm/ or /pypi/` |
| `TestMissingFile` | No file | Error contains the file path |
| `TestPath` | Only `XDG_CONFIG_HOME=/x`; then only `HOME=/h` | `/x/aws-credential-helper/config.yaml`; `/h/.config/aws-credential-helper/config.yaml` |

- [ ] **Step 2: Run** `go test ./internal/settings`. Expected: build failure.
- [ ] **Step 3: Implement `Path` and `Load`.** Decode with `yaml.NewDecoder` and `KnownFields(true)`, and treat `io.EOF` as empty settings. Prefix every error with `could not read <path>: `.
- [ ] **Step 4: Run the three checks.** Expected: all pass.
- [ ] **Step 5: Commit** `go.mod go.sum internal/settings` as `feat: read the settings`.

### Task 3: Files

**Files:**
- Create: `internal/files/files.go`
- Test: `internal/files/files_test.go`

**Interfaces:**
- Produces, in package `files`:

```go
func Folder(variable string, underHome ...string) (string, error) // the variable's value, or a folder under home
func Read(path string) (string, error)                            // "" when the file does not exist
func Program(name string) (string, error)                         // full path; error "<name> is not in your PATH"
func Update(out io.Writer, tool, path, before, after string, dryRun bool) error
```

- [ ] **Step 1: Write the failing tests**

| Test | Assertion |
| --- | --- |
| `TestUpdateKeepsSymlinkModeAndBackup` | `path` is a symlink to a file with mode `0640` and text `old`. Afterwards it is still a symlink, the target holds `new` with mode `0640`, and one `<path>.bak-*` holds `old` |
| `TestUpdateCreatesPrivateFile` | In a missing folder, the new file has mode `0600`, and there is no backup |
| `TestDryRunWritesNothing` | The file is unchanged, the folder has one entry, the output is `docker: dry run, <path> not changed\n` |
| `TestNothingToChange` | With `before == after`, the output is `docker: nothing to change in <path>\n` and there is no backup |
| `TestOutputHidesContents` | With `after` holding `hidden`, the output does not contain it |
| `TestReadUnreadable` | `Read` of a folder returns an error containing its path |

- [ ] **Step 2: Run** `go test ./internal/files`. Expected: build failure.
- [ ] **Step 3: Implement.** `Update` writes a temporary file beside the resolved target, then renames it over the target. Its other messages are `<tool>: backup in <file>` and `<tool>: updated <path>`. The backup goes beside `path`, as `<path>.bak-<yyyymmddhhmmss>-<random>`, with the target's mode.
- [ ] **Step 4: Run the three checks.** Expected: all pass.
- [ ] **Step 5: Commit** `internal/files` as `feat: replace files safely`.

### Task 4: AWS

**Files:**
- Create: `internal/fakeaws/fakeaws.go`, `internal/aws/{aws,ecr,codeartifact,eks,codecommit}.go`
- Test: `internal/aws/aws_test.go`

**Interfaces:**
- Consumes: Task 1's types and interfaces.
- Produces:
  - `aws.Source`, a struct with the field `Now func() time.Time`, whose methods satisfy all five interfaces of Task 1; `aws.New() Source` uses `time.Now`.
  - `fakeaws.New(t testing.TB) string`: the URL of a server that closes with the test. `<key>` and `<region>` come from the request's `Credential=<key>/<date>/<region>/` header. The key `DENIED` gets status 400 and `{"__type":"AccessDeniedException"}`.

| Request | Reply |
| --- | --- |
| `POST /` | `{"authorizationData":[{"authorizationToken": base64("AWS:<key>:<region>")}]}` |
| `POST /v1/authorization-token` | `{"authorizationToken":"<key>:<region>:<domain>:<domain-owner>:<duration>"}`, the last three from the query |
| `GET /clusters/<name>` | `{"cluster":{"arn":"arn:aws:eks:<region>:123456789012:cluster/<name>","endpoint":"https://<name>.example","certificateAuthority":{"data":"Q0E="}}}` |

- [ ] **Step 1: Write `fakeaws` and the failing tests.** Every test sets `AWS_ENDPOINT_URL` to the fake, `AWS_EC2_METADATA_DISABLED=true`, and `AWS_CONFIG_FILE` to a file with static keys for the profiles `from-settings` (key `SETTINGS`) and `from-shell` (key `SHELLPROFILE`). It clears every other `AWS_*` variable.

| Test | Assertion |
| --- | --- |
| `TestLogin/settings` | Profile `from-settings`: ECR secret `SETTINGS:eu-west-1`, user `AWS` |
| `TestLogin/settings-win-over-shell` | The same with `AWS_ACCESS_KEY_ID=SHELLKEYS` set: still `SETTINGS:eu-west-1` |
| `TestLogin/shell-variables` | No profile, `SHELLKEYS`: `SHELLKEYS:eu-west-1` |
| `TestLogin/shell-profile` | No profile, `AWS_PROFILE=from-shell`: `SHELLPROFILE:eu-west-1` |
| `TestFailedLogin` | No login, then `DENIED`: error contains `no access to <host> with the AWS login of this shell`. A profile that does not exist: `with profile nope` |
| `TestCodeArtifact` | Secret `SHELLKEYS:us-east-1:example:123456789012:0`, user `aws` |
| `TestDescribeCluster` | ARN, endpoint and certificate of the fake |
| `TestEKS` | See below |
| `TestCodeCommit` | See below |

```go
func TestEKS(t *testing.T) {
	useFakeAWS(t) // sets the variables above, with SHELLKEYS as the login
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	got, err := Source{Now: func() time.Time { return now }}.EKS(t.Context(), credential.Cluster{Name: "example-dev", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	encoded, ok := strings.CutPrefix(string(got.Secret), "k8s-aws-v1.")
	link, err := base64.RawURLEncoding.DecodeString(encoded)
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	u, _ := url.Parse(string(link))
	q := u.Query()
	if u.Host != "sts.us-east-1.amazonaws.com" || q.Get("Action") != "GetCallerIdentity" ||
		q.Get("X-Amz-Expires") != "60" || q.Get("X-Amz-SignedHeaders") != "host;x-k8s-aws-id" {
		t.Error(u)
	}
	if !got.Expires.Equal(now.Add(14 * time.Minute)) {
		t.Error(got.Expires)
	}
}

// The expected value comes from botocore, for the same key, path and time.
func TestCodeCommit(t *testing.T) {
	useFakeAWS(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "AK")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_SESSION_TOKEN", "TOKEN")
	source := Source{Now: func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }}
	registry := credential.Registry{Host: "git-codecommit.us-east-1.amazonaws.com", Region: "us-east-1"}
	got, err := source.CodeCommit(t.Context(), registry, "v1/repos/example")
	const secret = "20260102T030405Z2856da9f86240e4867fdc71278d84b2803f8f9d23aad15132f71086dba83b6bb"
	if err != nil || got.Username != "AK%TOKEN" || string(got.Secret) != secret {
		t.Error(got.Username, string(got.Secret), err)
	}
}
```

- [ ] **Step 2: Run** `go test ./internal/aws`. Expected: build failure.
- [ ] **Step 3: Implement login, ECR, CodeArtifact and `DescribeCluster`.** Use `config.LoadDefaultConfig` with `WithRegion`, and `WithSharedConfigProfile` only when the profile is set. Wrap errors as `no access to <host or cluster> with <profile X | the AWS login of this shell>: <error>`. CodeArtifact asks for `DurationSeconds: 0`, so the token ends with the AWS session.
- [ ] **Step 4: Implement `EKS`.** The SDK has no direct call for this token:

```go
sts.NewPresignClient(sts.NewFromConfig(cfg)).PresignGetCallerIdentity(ctx, &sts.GetCallerIdentityInput{}, func(p *sts.PresignOptions) {
	p.ClientOptions = append(p.ClientOptions, func(o *sts.Options) {
		o.BaseEndpoint = aws.String("https://sts." + cluster.Region + ".amazonaws.com")
		o.APIOptions = append(o.APIOptions,
			smithyhttp.SetHeaderValue("x-k8s-aws-id", cluster.Name),
			smithyhttp.SetHeaderValue("X-Amz-Expires", "60"))
	})
})
```

The secret is `k8s-aws-v1.` plus the unpadded URL-safe base64 of the link. It expires after 14 minutes, one less than the cluster accepts, for slow clocks.

- [ ] **Step 5: Implement `CodeCommit`.** The SDK's signer cannot sign this, so use `crypto/hmac`. `stamp` is `20060102T150405` in UTC with no `Z`, `day` is its first eight characters, and `mac(key, text)` is HMAC-SHA256:

```
sum    = hex(sha256("GIT\n/<path>\n\nhost:<host>\n\nhost\n"))
text   = "AWS4-HMAC-SHA256\n<stamp>\n<day>/<region>/codecommit/aws4_request\n<sum>"
key    = mac(mac(mac(mac("AWS4"+secret, day), region), "codecommit"), "aws4_request")
secret = stamp + "Z" + hex(mac(key, text))
user   = access key, then "%" and the session token when there is one
```

- [ ] **Step 6: Run the three checks.** Expected: all pass.
- [ ] **Step 7: Commit** `go.mod go.sum internal/aws internal/fakeaws` as `feat: get passwords with the AWS SDK`.

### Task 5: Docker, and the program

**Files:**
- Create: `internal/tools/docker/answer.go`, `internal/tools/docker/link.go`, `cmd/aws-credential-helper/main.go`, `scripts/build.sh`
- Modify: `.gitignore` (add `/dist/`)
- Test: `cmd/aws-credential-helper/harness_test.go`, `cmd/aws-credential-helper/docker_test.go`

**Interfaces:**
- Consumes: `settings.Load`, `files.*`, `aws.New`, `fakeaws.New`, `credential.ECR`.
- Produces:

```go
// package docker
func Answer(ctx context.Context, action string, in io.Reader, out io.Writer, registries []credential.Registry, source credential.ECR) error
func IsLinked(registries []credential.Registry) (bool, error)
func Link(out io.Writer, registries []credential.Registry, dryRun bool) error

// package main, harness_test.go
type home struct{ dir, bin string } // bin holds links to every program name
type result struct{ stdout, stderr string; code int }
func newHome(t *testing.T, config string) *home
func (h *home) run(t *testing.T, stdin string, env []string, name string, args ...string) result
```

- `scripts/build.sh [folder]` (default `dist`) builds `aws-credential-helper` there, plus a relative symlink for each of the other six names.
- `TestMain` runs the script once. `newHome` sets `HOME`, `DOCKER_CONFIG`, `PNPM_CONFIG_HOME`, `XDG_CONFIG_HOME`, `KUBECONFIG`, `GIT_CONFIG_GLOBAL` and `AWS_CREDENTIAL_HELPER_CONFIG` under `t.TempDir()`, `PATH` to `bin:/usr/bin:/bin`, and the AWS variables of Task 4 with the login `SHELLKEYS`.

- [ ] **Step 1: Write the harness and the failing tests.** `REGISTRY` is `123456789012.dkr.ecr.eu-west-1.amazonaws.com`.

| Test | Assertion |
| --- | --- |
| `TestDockerGet` | Stdin `https://<REGISTRY>/v2/\n`: JSON with `ServerURL` equal to the trimmed input, `Username` `AWS`, `Secret` `SHELLKEYS:eu-west-1`; the same under both Docker program names |
| `TestDockerGetUnknown` | Stdin `ghcr.io`: code 1, stdout exactly `credentials not found in native keychain\n` |
| `TestDockerGetFailedLogin` | Key `DENIED`: code 1, stdout contains `no access to <REGISTRY>` |
| `TestDockerWithoutSettingsFile` | `config.yaml` deleted: code 1, stdout contains its path |
| `TestDockerStoreEraseList` | `store` and `erase`: code 0, no output; `list`: `{}`. All without a settings file |
| `TestDockerLinkOnlyAdds` | From `{"z": 1, "auths": {"ghcr.io": {"auth": "hidden"}}, "credHelpers": {"gcr.io": "gcloud"}, "a": "é<"}`: the file is that object, in that order, with `REGISTRY` added to `credHelpers`, indented with tabs. The output does not contain `hidden`. A second `link` says `nothing to change` |
| `TestDockerLinkStops` | `credHelpers` with `ecr-login` for `REGISTRY`, then `{ broken`: code 1, file unchanged |
| `TestStatus` | `docker    unlinked\n`, then `docker    linked\n` after `link`; code 0 both times |
| `TestArguments` | `link docker --dry-run` and `link --dry-run docker` both write nothing. `link nope` fails with `unknown tool: nope`. No command prints usage with code 1 |

- [ ] **Step 2: Run** `go test ./cmd/...`. Expected: `TestMain` fails, because `scripts/build.sh` does not exist.
- [ ] **Step 3: Implement `docker`.** `Link` checks that `docker-credential-aws-credential-helper` is in `PATH`, sets each `credHelpers` key with `sjson` (escape the dots with `\.`), then formats with `json.Indent` and a tab, because `sjson` leaves uneven spaces. If another helper is set, the error is `<path> already has another helper for <host>`.
- [ ] **Step 4: Implement `main.go`.** Switch on `filepath.Base(os.Args[0])`. Read `--dry-run` by hand, because the `flag` package stops at the first tool name. With no names, `link` and `status` cover every tool with a section. If a named tool has none, the error is `nothing for <tool> in <path>`; if no tool has one, `nothing configured in <path>`. `status` prints with `%-9s %s\n`.
- [ ] **Step 5: Run the three checks.** Expected: all pass.
- [ ] **Step 6: Commit** `.gitignore go.mod go.sum cmd scripts internal/tools/docker` as `feat: give Docker its password`.

### Task 6: pnpm

**Files:**
- Create: `internal/tools/pnpm/answer.go`, `internal/tools/pnpm/link.go`
- Modify: `cmd/aws-credential-helper/main.go`
- Test: `cmd/aws-credential-helper/pnpm_test.go`

**Interfaces:**
- Consumes: the harness of Task 5, `files.*`, `credential.CodeArtifact`.
- Produces: `Answer(ctx, out io.Writer, registries []credential.Packages, source credential.CodeArtifact) error`, and `IsLinked` and `Link` shaped like Docker's.

- [ ] **Step 1: Write the failing tests.** `URL` is `https://example-123456789012.d.codeartifact.us-east-1.amazonaws.com/npm/private/`, and `ADDRESS` is `URL` without `https:`.

| Test | Assertion |
| --- | --- |
| `TestPnpmLink` | Lines `registry=<URL>` and `<ADDRESS>:tokenHelper=<bin>/aws-credential-helper-codeartifact-pnpm` in `auth.ini` |
| `TestPnpmLinkScopes` | Scopes `@a` and `@b`: `@a:registry=<URL>` and `@b:registry=<URL>`, no `registry=` line |
| `TestPnpmLinkNoFinalNewline` | From `x=1` with no newline: the first line is still `x=1`, the rest as above |
| `TestPnpmLinkStops` | Existing `registry=https://other/`, or `<ADDRESS>:_authToken = hidden`: code 1, file unchanged, output names the key but not `hidden` |
| `TestPnpmAnswer` | After `link`, stdout is `SHELLKEYS:us-east-1:example:123456789012:0\n` |
| `TestPnpmAnswerAfterRegistryChange` | `config.yaml` changed to `/npm/other/` after `link`: the helper fails with `run: aws-credential-helper link pnpm`, and `link` fails naming the old address |
| `TestPnpmTwoRegistries` | Two `/npm/` entries: code 1, `exactly one npm registry` |

- [ ] **Step 2: Run** `go test ./cmd/... -run Pnpm`. Expected: FAIL.
- [ ] **Step 3: Implement**, following `src/aws_credential_helper/tools/pnpm.py`. `auth.ini` is in `$PNPM_CONFIG_HOME`, else `$XDG_CONFIG_HOME/pnpm`, else `~/Library/Preferences/pnpm` on a Mac and `~/.config/pnpm` on Linux. pnpm does not say which registry it needs, so `Answer` first checks that `auth.ini` links the one in the settings.
- [ ] **Step 4: Run the three checks.** Expected: all pass.
- [ ] **Step 5: Commit** `cmd internal/tools/pnpm` as `feat: give pnpm its token`.

### Task 7: uv

**Files:**
- Create: `internal/tools/uv/answer.go`, `internal/tools/uv/link.go`
- Modify: `cmd/aws-credential-helper/main.go` (also answer to the name `keyring`)
- Test: `cmd/aws-credential-helper/uv_test.go`

**Interfaces:**
- Produces: `Answer(ctx, args []string, out io.Writer, registries []credential.Packages, source credential.CodeArtifact) error`, returning `ErrNotConfigured` for any request that is not ours; `OtherKeyring() string`, the first other `keyring` in `PATH` or `""`; `IsLinked` and `Link` shaped like Docker's.

- [ ] **Step 1: Write the failing tests**

| Test | Assertion |
| --- | --- |
| `TestUvLink` | From `[pip]\nx = 1\n`: `uv.toml` starts with `keyring-provider = "subprocess"\n[pip]`, and `<bin>/keyring` resolves to the binary |
| `TestUvLinkDryRun` | Neither the file nor `keyring` changes |
| `TestUvLinkStops` | `keyring-provider = "disabled"`, or another program at `<bin>/keyring`: code 1, nothing changed |
| `TestUvAnswer` | `keyring get https://aws@example-123456789012.d.codeartifact.us-east-1.amazonaws.com/pypi/private/simple/ aws` prints the token |
| `TestUvPassesOtherRequests` | With a script named `keyring` later in `PATH` that prints `other $*`: `keyring get https://pypi.example u` and `keyring --version` print its output |
| `TestUvNoOtherKeyring` | The same requests with no other `keyring`: code 1, empty stdout |

- [ ] **Step 2: Run** `go test ./cmd/... -run Uv`. Expected: FAIL.
- [ ] **Step 3: Implement**, following `src/aws_credential_helper/tools/uv.py`. The setting goes on the first line, because it must come before any table. `main` hands other requests over with `syscall.Exec`.
- [ ] **Step 4: Run the three checks.** Expected: all pass.
- [ ] **Step 5: Commit** `cmd internal/tools/uv` as `feat: give uv its token`.

### Task 8: kubectl

**Files:**
- Create: `internal/tools/kubectl/answer.go`, `internal/tools/kubectl/link.go`
- Modify: `cmd/aws-credential-helper/main.go`
- Test: `cmd/aws-credential-helper/kubectl_test.go`

**Interfaces:**
- Produces: `Answer(ctx, cluster string, out io.Writer, clusters []credential.Cluster, source credential.EKS) error`; `IsLinked(clusters []credential.Cluster) (bool, error)`; `Link(ctx, out io.Writer, clusters []credential.Cluster, source credential.Clusters, dryRun bool) error`.

- [ ] **Step 1: Write the failing tests**

| Test | Assertion |
| --- | --- |
| `TestKubectlAnswer` | JSON with `kind` `ExecCredential`, `apiVersion` `client.authentication.k8s.io/v1beta1`, `status.token` starting `k8s-aws-v1.`, and `status.expirationTimestamp` like `2026-01-02T03:18:05Z` |
| `TestKubectlAnswerUnknown` | Cluster `nope`: code 1, stderr contains `nope` |
| `TestKubectlLinkNew` | Two clusters, no file: two contexts, users and clusters, and no `current-context` |
| `TestKubectlLinkKeepsTheRest` | A file with a comment, `current-context: mine` and a context `mine`: all three remain, and the new entries follow |
| `TestKubectlLinkStops` | An existing user `example-dev` with a token `hidden`: code 1, file unchanged, no `hidden` in the output |
| `TestKubectlLinkFirstFile` | `KUBECONFIG=:<a>:<b>`: only `<a>` is written |
| `TestKubectlLinkOnlyByName` | `link` with no names prints `kubectl: left out, to include it run: aws-credential-helper link kubectl` and writes no kubeconfig |

- [ ] **Step 2: Run** `go test ./cmd/... -run Kubectl`. Expected: FAIL.
- [ ] **Step 3: Implement** by appending to `yaml.Node` trees, which keep comments and order; encode with `SetIndent(2)`. An empty file starts as `apiVersion: v1`, `kind: Config`. A list can be missing, `null` or `[]`. The cluster entry is named by its ARN and reused if already there. The context and the user take the cluster's name, and the user runs:

```yaml
exec:
  apiVersion: client.authentication.k8s.io/v1beta1
  command: aws-credential-helper-eks-kubectl
  args: [example-dev]
  interactiveMode: IfAvailable
```

- [ ] **Step 4: Run the three checks.** Expected: all pass.
- [ ] **Step 5: Commit** `cmd internal/tools/kubectl` as `feat: give kubectl its token`.

### Task 9: Git

**Files:**
- Create: `internal/tools/git/answer.go`, `internal/tools/git/link.go`
- Modify: `cmd/aws-credential-helper/main.go`
- Test: `cmd/aws-credential-helper/git_test.go`

**Interfaces:**
- Produces: `Answer(ctx, action string, in io.Reader, out io.Writer, registries []credential.Registry, source credential.CodeCommit) error`, and `IsLinked` and `Link` shaped like Docker's.

- [ ] **Step 1: Write the failing tests.** `HOST` is `git-codecommit.us-east-1.amazonaws.com`.

| Test | Assertion |
| --- | --- |
| `TestGitFill` | After `link git`, `git credential fill` with `protocol=https`, `host=<HOST>`, `path=v1/repos/example` prints `username=SHELLKEYS` and a `password=` matching `^\d{8}T\d{6}Z[0-9a-f]{64}$` |
| `TestGitIgnoresOthers` | `get` for `github.com`, and `store` and `erase` for `HOST`: code 0, empty stdout |
| `TestGitWithoutPath` | `get` for `HOST` with no `path`: code 1, stderr contains `useHttpPath` |
| `TestGitLink` | `git config --global --get-all credential.https://<HOST>.helper` prints an empty line, then `!aws-credential-helper-codecommit-git`. A second `link` adds nothing |
| `TestGitLinkStops` | An existing `credential.https://<HOST>.username`: code 1, file unchanged |
| `TestGitLinkDryRun` | File unchanged |

- [ ] **Step 2: Run** `go test ./cmd/... -run Git`. Expected: FAIL.
- [ ] **Step 3: Implement**, following `src/aws_credential_helper/tools/git.py`. `Link` runs `git config --global`: `--add <key>.helper ""`, `--add <key>.helper "!aws-credential-helper-codecommit-git"`, and `<key>.UseHttpPath true`. The empty helper stops others, such as the Keychain, from saving a password that expires. `git config` exits 1 for "not found".
- [ ] **Step 4: Run the three checks.** Expected: all pass.
- [ ] **Step 5: Commit** `cmd internal/tools/git` as `feat: give Git its CodeCommit password`.

### Task 10: Real tools, and the README

**Files:**
- Modify: `README.md`

**Interfaces:**
- Consumes: `scripts/build.sh` and the five tools.

- [ ] **Step 1: Prepare a separate setup**, so the person's own files stay as they are. The settings copy drops `profile`, so the shell's login is used. Then delete from the copy any cluster that login cannot reach, because `link kubectl` asks AWS about each one.

```bash
scripts/build.sh dist
export T="$(mktemp -d)" PATH="$PWD/dist:$PATH"
grep -v '^ *profile:' ~/.config/aws-credential-helper/config.yaml > "$T/config.yaml"
export AWS_CREDENTIAL_HELPER_CONFIG="$T/config.yaml" DOCKER_CONFIG="$T/docker" PNPM_CONFIG_HOME="$T/pnpm" \
  XDG_CONFIG_HOME="$T/xdg" KUBECONFIG="$T/kube" GIT_CONFIG_GLOBAL="$T/gitconfig"
```

- [ ] **Step 2: Run each real tool** from a shell that is signed in to AWS, taking real names from the settings file and writing none into the repository.

| Command | Expected |
| --- | --- |
| `aws-credential-helper link docker pnpm uv kubectl git`, then `status` | Five lines ending in `linked` |
| `docker manifest inspect <registry>/<image>:<tag>` | The manifest |
| `pnpm view <private package> version` | A version |
| `uv pip install --dry-run --index-url https://aws@<host>/pypi/<repository>/simple/ <package>` | A resolved version |
| `kubectl --context <cluster> version` | A server version |
| `git ls-remote https://<codecommit host>/v1/repos/<repository>` | A list of refs |

- [ ] **Step 3: Update `README.md`.** Add a "Go version" section after "Python version" with: build with `scripts/build.sh`, put `dist/` in `PATH`, run `aws-credential-helper link`; it needs only the AWS login of the shell; `profile` is optional; a misspelled key is an error; with no AWS login, a tool can wait about five seconds, because the SDK also looks for a login that EC2 provides.
- [ ] **Step 4: Check for private names.** Search the tracked files for every host, cluster and profile in `~/.config/aws-credential-helper/config.yaml`. Expected: no match.
- [ ] **Step 5: Run the three checks**, then commit `README.md` and this plan as `docs: explain the Go version`.
