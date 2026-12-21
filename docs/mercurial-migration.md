# Importing Mercurial repositories

The GitLab migration form supports Heptapod repositories through two explicit
modes:

* **This is a native Mercurial repository (Heptapod)** keeps the repository as
  a Mercurial store. Pull mirrors use `hg pull --update`, push mirrors use
  `hg push`, and clients can use the Mercurial HTTP wire protocol or SSH
  `hg serve --stdio`.
* **Convert Mercurial to Git** uses the `hg-git` extension and stores a normal
  Gitea Git repository for consumers that require Git compatibility.

Native Mercurial migrations intentionally skip Git-only metadata and Git LFS.
Native repositories are not opened through Gitea's Git object/index services;
the backend metadata keeps Git and Mercurial storage paths separate. The host
image must include `hg`; `hg-git` is required only for the conversion mode.

The native HTTP and SSH adapters enforce the authenticated Gitea repository
permission before accepting a Mercurial changegroup. Mercurial-specific
concepts such as phases, topics and evolve history remain in the Mercurial
store rather than being flattened into Git.

## Docker runtime requirements

The container image must provide Mercurial and the `hg-git` Python extension.
The extension is loaded explicitly only for Mercurial-to-Git conversion; it is
not enabled globally because a global hg-git extension can interfere with
native Mercurial repository discovery.
For an existing rootless Gitea volume layout, mount the repository data volume
at both `/var/lib/gitea` and `/data`, mount the custom volume at
`/data/gitea/custom`, and mount the configuration volume at
`/data/gitea/custom/conf`. Set `GITEA_APP_INI` to
`/data/gitea/custom/conf/app.ini` and disable the embedded Gitea SSH server
when the container's OpenSSH service is used (`GITEA__server__START_SSH_SERVER=false`).
This keeps existing Git repositories and configuration paths intact while the
native Mercurial SSH command is dispatched through the same authorized
`gitea serv` entry point.
