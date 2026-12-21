# Complete Mercurial support
Branch: `feature/complete-mercurial-support` (based on `origin/main`)
Delivery: one feature branch; tests: Go unit/integration tests plus Mercurial CLI fixtures where available

## Specs

### S1 — Preserve Git behavior
Authorized scope: Existing Git repositories, Git imports, Git mirrors, Git HTTP/SSH smart protocol, hooks, and storage behavior must remain unchanged.
Acceptance: Existing Git-focused tests pass; differential checks show no unrequested behavior changes.
Checks: `go test ./modules/git/... ./services/mirror/... ./services/repository/...` and relevant integration tests.

### S2 — Native Mercurial repository model
User exact request: "quiero soporte total mercurial que sean repositorios o git o repositorios mercurial y que tengan total compatibilidad con cada uno"
Acceptance: Define and implement repository backend metadata and lifecycle so a repository can be Git or Mercurial without confusing the two formats.
Checks: model/migration tests, repository creation/readback tests, backend selection tests.

### S3 — Mercurial protocols and repository operations
User exact request: "tanto para importarlos, mirror o lo que sea"
Acceptance: Support Mercurial clone/pull/push and mirror lifecycle through explicit Mercurial backend operations, with authorization, timeouts, credential redaction, and safe command argument handling.
Checks: protocol/adapter tests with fixture repositories; negative-path tests.

### S4 — Git compatibility and conversion
User exact request: "sin dañar lo que ya el código actual maneja con el protocolo git"
Acceptance: Existing Git repositories and the current Git-native import path stay Git-native; Mercurial-to-Git conversion remains available only when explicitly requested.
Checks: differential Git tests and conversion regression tests.

### S5 — Operator/developer delivery
User exact request: "pueda hacerse un PR con esa mejora y puedes incluir todo el código de mejora en una unica rama donde diga soporte mercurial completo"
Acceptance: All in-scope implementation, tests, docs, migrations, and container/runtime requirements are in this branch with reviewable commits and PR-ready documentation.
Checks: full applicable test suites, Docker build/runtime checks, migration rollback/readback evidence.

### S6 — Native Mercurial web browsing
User exact request: "implementalo ya que no tiene sentio no poder ver los archivos ni nada y agregalo en la misma rama en la que se esta trabajando"
Acceptance: A native Mercurial repository page must expose a web file tree, file contents, and revision history without converting the repository to Git; existing Git routes remain unchanged.
Checks: Mercurial browser handler tests with temporary repositories, package compile checks, and live authenticated page verification.

## Tasks
- T1 (S1): Map Git-only contracts and define backend boundary. Route: delegated exploration. Status: complete. Commit: a0a9bf3.
- T2 (S2): Add repository backend metadata and migration with safe default Git. Route: inline after map. Status: complete. Commit: 6943f11.
- T3 (S3): Implement Mercurial backend adapters for repository operations and mirrors. Route: inline/delegated after map. Status: complete. Commit: 1220e46, baafb54, caf91ef.
- T4 (S4): Integrate web/API/import flows and preserve Git path. Route: inline after T2/T3. Status: complete. Commit: f136753, acb4142.
- T5 (S5): Add tests, docs, Docker/runtime support, and PR readiness checks. Route: inline/delegated verification. Status: complete for the authorized homelab rollout; PR review remains a human delivery decision. Commit: 57a01f0, 03477f0, 9f7aff1, f31f215, acb4142, pending-doc.
- T6 (S6): Add native Mercurial web file tree, file view, and revision history. Route: inline after focused mapping. Status: complete. Commit: 9011ada, e9f1cce, cd79909.
- T7 (S6): Close remaining visual parity gaps with Git repository home. Route: inline. Status: complete. Commit: pending.
- T8 (S6): Reuse Gitea's native repository file-list template and remove Mercurial-specific inline styling. Route: inline. Status: complete. Commit: pending.
- T9 (S6): Align Mercurial creation metadata with the backend's actual default branch. Route: inline. Status: complete. Commit: pending.

## Log
L1: "quiero soporte total mercurial que sean repositorios o git o repositorios mercurial y que tengan total compatibilidad con cada uno, tanto para importarlos, mirror o lo que sea y toma en cuenta que puede ser una mejora que puede hacerse a partir de https://github.com/joseagrc/gitea/tree/main para que pueda hacerse un PR con esa mejora y puedes incluir todo el código de mejora en una unica rama donde diga soporte mercurial completo sin dañar lo que ya el código actual maneja con el protocolo git"
L2: 2026-12-21: User selected native Mercurial repository/protocol support rather than Git-only conversion.
L3: T1 evidence: repository storage, HTTP smart protocol, SSH command dispatch, and mirror services are Git-specific; native Hg requires a separate backend/protocol path.
L8: Added Mercurial HTTP wire-protocol handling through a short-lived per-request hgweb process bound to localhost; targeted repository/web tests pass. Commit: fa47404.
L7: Fixed zero-timeout Mercurial command handling so native `hg init` is not cancelled immediately; targeted command tests pass. Commit: 6302859.
L6: Added a guarded Mercurial SSH `hg -R <repo> serve --stdio` path with a pre-changegroup hook that enforces the authenticated user write permission; targeted cmd/private/repository tests pass.
L5: T2 implemented `RepositoryBackend` metadata with Git default, migration 387, API exposure, and native Mercurial repository creation via `hg init`; targeted model/migration/repository/API tests pass. Commit: 6b477d0.
L4: Current evidence: upstream Gitea issue #458 documents that many code paths assume Git and maintainers considered native Mercurial a large, coordinated architectural effort. The implementation must therefore establish an explicit backend boundary before broad feature work.
L9: Native Mercurial pull mirrors now clone with hg, sync with hg pull --update, and native push mirrors configure an hg path and use hg push; Git mirror paths remain unchanged. Focused Go tests could not complete because the Docker Go toolchain exhausted the available disk while downloading dependencies; gofmt and diff checks passed.
L10: Mercurial migration now defaults to a native Mercurial backend; `mercurial_to_git` is an explicit compatibility conversion option. Native migrations skip Git-only metadata/indexing paths and bypass Git repository context setup, while Git and conversion imports retain their existing flow. Package compile checks for repository, migration, task, context, and API packages passed in Go 1.27.
L11: Runtime smoke tests on the built image verified Mercurial 7.2.6, hg-git 1.3.0, native clone, and the authorization hook. The hg-git conversion path was corrected to create a temporary non-bare Git repository and a bookmark before pushing, matching hg-git's documented conversion requirements.
L12: Native Mercurial repository pages now avoid Git context/ref resolution and render a dedicated clone/protocol page; the repository assignment middleware skips Git opening, branch syncing, and pull-request setup for Mercurial backends. Package compile checks passed after this change.
L13: Built and pushed Docker image `joseagrc/gitea:mercurial-native-acb4142` (digest `sha256:097148db7e597277f63e3342a13a5159ed64f44b2ec236cd62cdb862cba02e1c`). Homelab container replacement was not performed because remote Docker/Portainer access became unresponsive during the safe inspection phase.
L14: Built and pushed the amd64 image `joseagrc/gitea:mercurial-native-acb4142-amd64` (digest `sha256:34017b005918a9e66d54133b0d20171905be9d4fae30a4a9596432b774e3ced1`) and updated the Portainer-managed stack. The running container is compose-managed on this image, serves HTTP 200 externally, reports Gitea version `a6ae945`, and includes Mercurial 7.2.6 plus hg-git 1.3.0. The authenticated migration UI visibly exposes separate native Mercurial and Mercurial-to-Git options.
L15: User reported that native Mercurial repositories showed only clone instructions. Investigation confirmed this was an intentional landing-page limitation in `templates/repo/mercurial.tmpl`; T6 adds the missing native web browser without changing Git routes.

L16: Added native Mercurial web browsing with manifest-based tree listing, hg cat file views, revision history, path traversal protection, and unchanged Git routing. Fixed Mercurial manifest parsing to use default line output because the `{file}` template keyword is empty on supported hg versions. Built and pushed `joseagrc/gitea:mercurial-native-browser-e9f1cce` (digest `sha256:3c77080e90026c848f02edf3759e8fc2b3921e32785b883374679c6b3e836734`), deployed the compose-managed homelab container, and verified the authenticated live page lists directories/files and revision history.

L17: Reworked the native Mercurial page to use Gitea's repository header, navigation, summary counters, branch dropdown, file icons, and compact Mercurial badge. Removed the large native-Mercurial information panel. Built and deployed `joseagrc/gitea:mercurial-native-ui-cd79909` (digest `sha256:abe6e5d706e5760e247c09b70dff6557f09d9837ef0b5cab0debfaf5dabe9658`); live Chrome verification shows the Mercurial badge, default branch, 4 branches, file tree, and revision history.
L18: Compared the Mercurial page against `joseagrc/dgii-ecf-engine` and completed Gitea visual parity: shared Code/clone panel, repository sidebar, rendered README, file tree, summary counters, and Mercurial badge. Remote inspection proved the native Tryton repository contains 38 named branches (`hg branches --closed`); the previous 4-branch display came from hiding closed branches with `hg branches`. The browser now includes closed branches. Built and deployed `joseagrc/gitea:mercurial-native-ui-5c8c87c` (digest `sha256:9d6b67f73c6b643a7bf32874bae3c11b1b5ca5281293fc243093a65cab4a4617`); live Chrome verification shows 38 branches, Code button, file tree, rendered README, and sidebar without template errors.
L19: 2026-12-21: Final visual-parity pass against `dgii-ecf-engine`: Mercurial now uses the shared repository header/navigation including Actions and Pull Requests, Git-like file table with latest commit metadata, branch selector, New Pull Request/Add File controls, rendered README and sidebar statistics. History uses `ancestors(revision)` so all 61,175 commits are counted; closed named branches remain visible (38); synthetic `tip` is excluded from the 13,970 Mercurial tags. Language statistics and repository size are populated from the native checkout. Built and deployed `joseagrc/gitea:mercurial-native-ui-identical-5` (digest `sha256:6a7e27d661ab6d9126fab773c17932343ce6df4d8ce95e5cc6f9b17a9b00a05c`) with running compose-managed container and external HTTP redirect/live availability.

L20: 2026-12-21: User authorized implementation of the remaining visual parity fixes after evaluation showed zero commits, incorrect default branch, Mercurial-only mirror/badge text, missing commit metadata, non-identical README chrome, and incorrect Git size label.
L21: 2026-12-21: Replaced the slow Mercurial ancestors query with bounded history and tip-revision counting (112,988 commits), added commit hash/author/date metadata, aligned README and sidebar chrome with Git, hid Mercurial-only badge/mirror text, and deployed image `joseagrc/gitea:mercurial-native-ui-identical-6` (digest `sha256:59ef0fd3dbd629c11436e86486428def73495028740bef8be4a248e94d079bde`).
L22: 2026-12-21: Reused `templates/repo/view_list.tmpl` for native Mercurial entries, removed the duplicated custom file-list markup, and replaced the inline file-view style with Gitea's native `file-view-container` classes. Built and deployed amd64 image `joseagrc/gitea:mercurial-native-ui-native-template-amd64` (digest `sha256:d40d1ff9f9e26a3c038f2624db1d6e79bb22f4431e83ab6a625004ddb2405769`); container is running with restart 0 and external HTTP 303.
L23: 2026-12-21: Audited repository creation and migration flows. Mercurial creation now stores `default` instead of Git's `main`; native Mercurial migrations discover the tip branch with `hg log` and persist it as `DefaultBranch`. Built and deployed amd64 image `joseagrc/gitea:mercurial-native-default-branch` (digest `sha256:6390008cfab52f70cd9476ad08c2b736c4a59c1cc247c2db95999b5622bf6b1b`); container is running with restart 0 and external HTTP 303.
