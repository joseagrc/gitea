# Importing Mercurial repositories

Gitea stores repositories as Git repositories. The GitLab migration form can
import a Mercurial project from Heptapod by selecting **This is a Mercurial
repository (Heptapod)**. The migration performs a one-time conversion with
Mercurial and the `hg-git` extension, then stores the resulting Git repository
normally.

The Gitea host running the migration must have both `hg` and the `hg-git`
extension installed and enabled. Issues, merge requests, labels, milestones,
releases and comments continue to be imported through the GitLab-compatible
Heptapod API.

This is an import conversion, not native Mercurial hosting. Pull mirrors and
Git LFS are deliberately rejected for this mode. Mercurial-specific concepts
such as evolve history, phases, topics and named-branch semantics cannot be
represented completely by Git and should be validated after the import.
