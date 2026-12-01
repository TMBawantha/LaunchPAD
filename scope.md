# LaunchPAD V1 scope

LaunchPAD is an independent open-source project for provisioning and managing projects, managing LaunchPAD user accounts, and assigning users to projects. A project links a Postgres record, a GitHub repository, and a server directory. Developer host access is a separate design proposal, not a requirement for a V1 project to become active.

## Project identity and inputs

- An authorized operator supplies the project display name, GitHub repository name, and server path in the GUI. The display name and repository name can differ. The GitHub organization and installation are configured by the service operator, not entered per project.
- Assign a stable LaunchPAD project ID. Store the requested metadata, the linked server path, the repository’s immutable GitHub ID, its current name and HTTPS URL, the environment-to-branch mapping, and provisioning status. A repository rename does not change its identity.
- Exact name and path rules, initial commit contents, filesystem permission defaults, and the final database schema are open decisions. Do not assume a working copy is a public webroot or a live deployment.

## Project provisioning workflow

| Step | Operation | Completion criteria |
|---|---|---|
| 1. Validate | Check required fields and validate the project name, repository name, and server path. | Invalid input returns field-specific errors before external resources change. |
| 2. Preflight | Check GitHub connectivity and App permissions, repository and directory conflicts, filesystem writability, and available disk space. | Known conflicts or unmet prerequisites stop the run. Passing preflight does not guarantee later writes succeed. |
| 3. Register | Save the project and associate the run with its stable ID. | Every subsequent step can be traced to this project and run. |
| 4. Create directories | Use Go filesystem APIs to create the project root and its `stage/` and `prod/` children. | The expected directories exist. Do not silently take ownership of an unrelated directory. |
| 5. Create repository | Use the configured GitHub App installation to create an empty repository in the configured organization. Default to private. Persist the returned repository ID, name, and HTTPS URL. | The project points to the repository actually returned by GitHub. |
| 6. Seed `main` | Initialize Git in `prod/`, make the initial commit, configure the HTTPS `origin`, and push `main`. | The remote `main` exists at the initial commit; the remote URL contains no credentials. |
| 7. Seed `stage` | Create `stage` from that same initial commit, push it, and check out the remote `stage` branch in `stage/`. Leave `prod/` on `main`. | One repo, two working copies, one initial history. No independent second initial commit. |
| 8. Configure branch policy | Set `main` as the default and apply its pull-request requirement after the initial seed push. | Subsequent changes to `main` follow the PR requirement. Bootstrap does not leave a standing bypass. Exact merge rules and exceptions are open. |
| 9. Verify and activate | Read back the repository, remote branches, default branch and branch policy. Verify the root and both working copies, their checked-out branches, and their remotes. | Mark `Active` only once all required checks pass. Creating folders or a repo alone is not success. |

Initial working-copy setup is not a deployment. If a checkout is ever placed under a served path, `.git` must not be served publicly. GitHub organization membership, teams, deployment webhooks, and GitHub Actions are not needed for this workflow.

## GitHub App and Git authentication

1. Configure the organization, App ID, installation ID, and private-key location. Restrict access to the key to the backend. No credentials are committed or hardcoded.
2. The Go GitHub module signs a short-lived App JWT locally. It sends the JWT, not the private key, over HTTPS to request an installation access token. GitHub issues the installation token.
3. Use the installation token for repository API operations and provide ephemeral HTTPS credentials to Git for the initial push and clone. Once a repository exists, narrow credentials to the repository where supported. Grant only the permissions required for each operation.
4. Cache installation tokens in memory by installation, repository scope, and permissions. Refresh before reported expiry; do not request a new token for every call or reuse a token across incompatible scopes.
5. Do not write credentials to remote URLs, `.git/config`, logs, audit records, or UI errors. V1 App credentials are for automation only, not a shared developer identity.

The exact GitHub App permission set and mechanism for passing credentials to provisioning Git subprocesses are open decisions. A developer-facing credential helper is not required to provision a project.

## Orchestration, recovery, and observability

- **Control flow:** Run a Go modular monolith. The project orchestrator invokes the project store, filesystem, Git, and GitHub modules directly for required steps. Internal events and SSE report progress; subscribers do not control provisioning order. Directory creation requires no separate agent, shell script, or UDS. No external message broker is required.
- **Lifecycle:** Proposed project states are `Pending` (registered, not started), `Provisioning` (run in progress), `Active` (verification passed), and `Failed` (a required step stopped the run). Track step outcomes separately from project status.
- **Safe retry:** Postgres, GitHub, and the filesystem do not share a transaction. Preserve completed step results and verify them before resuming an incomplete run. Retrying must not duplicate resources, reseed an already-created branch, or overwrite unrelated work. Existing-repository adoption and destructive rollback require explicit policies; neither is a default.
- **Directory created, repo rejected:** Show validation and directory creation as complete and repository creation as failed. Say that the directory exists but GitHub setup is incomplete. For a name conflict, show the corrective action, such as choosing a different name or requesting operator review. Keep the provider response in technical diagnostics and redact secrets.
- **Ambiguous repo creation:** A timeout may occur after GitHub creates the repository but before LaunchPAD receives its ID. Check the external state before retrying. If the repository cannot be safely attributed to the run, surface the conflict; do not silently adopt or delete it.
- **`main` seeded, `stage` incomplete:** Verify the existing repository and `main`, then complete the missing `stage` setup. Do not create a second initial commit or force-push over an existing branch.
- **Error contract:** Identify the module, failed step, error code, user-facing message, known reason, impact, resolution, retryability, and trace ID. Do not invent a reason when it is unknown. Separate user-facing guidance from technical diagnostics; neither may contain secrets.
- **Management UI:** List projects with identity and status. Show repo, directory, branch mapping, assigned users, provisioning run and step outcomes, and available recovery actions in project details. Propagate progress live without making stream delivery a condition for provisioning success.
- **Audit:** Record who initiated or retried provisioning, when it ran, step outcomes, and the final result. Relate records to the project, run, and trace ID. Record changes to user accounts and assignments without retaining secrets.

## LaunchPAD user accounts and assignments

| Action | Result |
|---|---|
| Create account | An authorized operator creates a LaunchPAD account. Record the actor, target account, action, and time. Do not create a Linux user, GitHub account, or database login. |
| List, view, and edit | Show account details, status, and assigned projects. Authorized edits update the account and leave an audit entry without silently changing assignments. |
| Disable or re-enable | Change the account status and audit the transition. Proposed behavior: disabling blocks LaunchPAD access but retains assignments. Existing-session handling is open. |
| Assign | Verify operator authorization and that the user and project exist. Store one relation per user/project pair; repeating the operation does not create a duplicate. Show the relation from both the project and user views. |
| Unassign | Remove only the selected relation. Preserve the user, project, repository, directories, and other assignments. Audit the actor, target user, project, action, and time. |
| Delete account | Remove the account from use, resolve its assignments, and preserve attribution in historical audit records. Do not delete projects, repositories, or project files. Soft versus permanent deletion and retention are open. |

Assignments are many-to-many LaunchPAD records. Adding or removing one does not grant or revoke Linux filesystem or SSH access, GitHub access, or database privileges. Environment labels (`stage`/`prod`), role or read/write labels, and expiry are open metadata choices, not permission grants. The sign-in mechanism, exact user fields, and operator role policy are also open.

## Developer host access — separate design proposal

This design requires a separate scope decision. A V1 user account or project assignment does not trigger these operations.

### Linux identity and access policy

- Maintain one Linux UID/GID identity per developer, reused across projects. Use OpenSSH with public keys as the preferred login method. SSH key rotation and password generation/reset are separate lifecycle controls; whether to enable password login is a policy decision.
- Keep desired access policy in LaunchPAD. Linux project groups and ACLs enforce filesystem permissions; Bubblewrap limits the visible filesystem. These are distinct from the LaunchPAD role that authorizes administrative actions.
- Create one stage group and one production group per project. Derive their names from the stable project ID so renaming a display name does not require changing groups. Set group ownership, ACLs, and setgid inheritance on managed directories. Linux groups are flat; role groups do not nest and must not implicitly grant access to every project.
- Example access policy: managers and senior developers can receive broader access, junior developers receive assigned stage access and explicitly approved production access, and interns can work locally without SSH access. The exact role matrix and production approval rules are open.
- Grant access by recording the desired environment grant, adding the developer to the relevant group, and making that workspace available to future sessions. Revoke by removing group membership and the workspace mapping. Running sessions can retain existing groups and mounts; immediate revocation also requires terminating affected sessions or processes. Temporary grants expire and use the same revocation path.
- Diagnose and repair drift between desired grants and actual groups, ACLs, and sandbox configuration. Do not restore revoked grants. Remove unused groups safely. Check the host’s supplementary-group limit per user; external filesystems may impose lower limits. Neither user nor group cleanup may delete project files or unrelated grants.

### SSH sessions and workspaces

1. OpenSSH authenticates the developer. A Go launcher resolves the Linux identity, loads the approved project/environment grants and runtime profiles, and launches the shell inside Bubblewrap. Configure SSH forwarding and alternate session paths so they do not bypass the workspace restrictions.
2. Bind-mount only authorized project directories, the developer’s home, and approved tooling. A writable mount is the original directory, not a copy: edits, deletes, Git operations, and build output change the actual checkout. Mount visibility is not a substitute for ACLs or backups.
3. Reuse host binaries and libraries through read-only mounts. Base tooling includes Bash, Git, curl, and coreutils. Optional profiles add Node/npm/pnpm, PHP/Composer, or the Go compiler; combine profiles where needed. Include required libraries, environment settings, system configuration, package dependencies, writable caches and temp directories, and approved DNS/network access. Mounting only a binary is insufficient.
4. Use cgroups v2 for CPU and memory limits. Disk quotas and process limits require a separate policy. Verify that tooling works, that unassigned paths and production secrets are inaccessible, and that revocation affects running sessions as intended. Do not give the full backend root access to perform account and group management.

Bubblewrap supplies a restricted filesystem view without a separate OS image, a per-developer file copy, or a resident sandbox daemon. It does not select safe mounts or configure runtimes by itself. The design targets reuse of existing host tools rather than Docker images, a full container environment, or a commercial filesystem virtualization dependency.

### Developer Git credentials

1. Git uses its built-in credential-helper protocol for normal HTTPS `clone`, `fetch`, `pull`, and `push` operations. Install a LaunchPAD helper separately from Git. Package it either as a shared executable or as a subcommand of the LaunchPAD binary; both run as a separate process from the backend.
2. Configure managed working copies locally to clear inherited helpers, select the LaunchPAD helper, and set `credential.useHttpPath=true`. Keep tokens, passwords, and private keys out of `.git/config`. Changes to local Git config cannot override backend authorization.
3. The helper requests credentials over a local LaunchPAD-owned UDS. The backend verifies the caller’s Linux UID using peer credentials (`SO_PEERCRED`), checks account status and repository access, and determines the allowed permission tier independently of the caller’s claims. Expose only the helper and necessary socket to approved workspaces, not backend private keys or other repositories.
4. Return a short-lived, repository-scoped credential only when authorized. Support Git’s `get`, `store`, and `erase` operations without persisting App tokens. Audit caller, repository, time, and outcome without logging credentials. If the backend is unavailable, credential issuance fails without a shared-secret fallback. Revocation stops new issuance, invalidates applicable cache entries, and handles outstanding issued credentials separately.
5. A credential request does not reliably distinguish a pull from a push. A repository write token cannot be restricted to `stage`, and a credential returned to Git cannot be assumed hidden from the developer who runs it. GitHub branch rules enforce `main` protection; GitHub cannot distinguish two Linux users sharing one App identity for branch bypass. Prefer personal GitHub credentials for developers unless a separate token distribution policy explicitly addresses these limits. V1 uses App tokens for automation only.

### Operator controls and diagnostics

Show account and role, Linux identity, project/environment grants, groups and ACLs, SSH keys, sandbox/profile status, active sessions, resource usage, IP restrictions, diagnostics, and audit history. Diagnose SSH, home-directory, group, ACL, sandbox, runtime, and Git failures. Audit logins, failed logins, access changes, and administrative actions. Proposed controls include forced logout, temporary production grants, configuration repair, emergency suspension covering sessions and credentials, and IP allow/deny rules. Per-user login restrictions and host-wide firewall bans are different operations.

## Boundaries with project infrastructure

- **Project databases:** A future integration can provision separate stage and production databases and application credentials. Use a distinct developer identity per database instance, with explicitly granted per-project/environment read-only, developer, or migration roles. Revoke grants independently of application credentials. A dedicated provisioner could use the database engine’s existing local socket with limited permissions, not a stored root password. That socket is independent of the developer Git helper socket and neither is required to create project directories.
- **Secrets:** Do not treat a hidden `.env` as sufficient isolation. Code running with injected environment variables can read them. A future design needs separate stage and production secrets, controlled injection, separate runtime identity, and trusted approval for code that receives production secrets.
- **Hosting and runtimes:** Domain/DNS, web server, proxy, TLS, and versioned runtime configuration are separate concerns. Optional DNS or TLS may remain pending without blocking V1 project activation. A branch checkout is not a running application.
- **Deployment:** Do not assume direct edits to a server checkout and release-based deployment are interchangeable. A future release workflow can prepare an exact commit in its own directory and switch a `current` pointer rather than updating live files in place. Deployment triggers, migrations, and release recovery are separate from project creation and assignment.
- **Destructive lifecycle actions:** This scope does not define project rename, archive, deletion, or deletion of linked resources. A stable identity supports tracking a renamed repository without approving a rename workflow.
