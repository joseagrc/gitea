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
