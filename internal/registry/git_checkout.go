package registry

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	git "github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"
)

func (s *GitSource) refresh(ctx context.Context) error {
	release, err := s.acquireLock(ctx)
	if err != nil {
		return err
	}
	defer release()

	state, stateErr := s.readState()
	checkoutExists := directoryExists(s.config.checkoutPath())
	if stateErr == nil && checkoutExists && s.now().Sub(state.LastFetch) < s.config.cacheTTL() {
		return nil
	}
	if !checkoutExists {
		return s.clone(ctx)
	}
	if stateErr != nil || state.Reference == "" {
		reference, err := resolveRemoteReference(ctx, s.config.URL, s.config.Ref)
		if err != nil {
			return err
		}
		state.Reference = reference.String()
	}
	return s.update(ctx, state.Reference)
}

func (s *GitSource) clone(ctx context.Context) error {
	reference, err := resolveRemoteReference(ctx, s.config.URL, s.config.Ref)
	if err != nil {
		return fmt.Errorf("resolve registry ref %q: %w", s.config.Ref, err)
	}
	base := filepath.Dir(s.config.checkoutPath())
	if err := os.MkdirAll(base, 0o700); err != nil {
		return fmt.Errorf("create registry cache directory: %w", err)
	}
	temporaryRoot, err := os.MkdirTemp(base, "clone-*")
	if err != nil {
		return fmt.Errorf("create temporary registry checkout: %w", err)
	}
	defer os.RemoveAll(temporaryRoot)
	temporaryCheckout := filepath.Join(temporaryRoot, "checkout")
	_, err = git.PlainCloneContext(ctx, temporaryCheckout, false, &git.CloneOptions{
		URL:           s.config.URL,
		ReferenceName: reference,
		SingleBranch:  true,
		Depth:         1,
		Tags:          git.NoTags,
	})
	if err != nil {
		return fmt.Errorf("clone registry: %w", err)
	}
	if err := os.Rename(temporaryCheckout, s.config.checkoutPath()); err != nil {
		return fmt.Errorf("promote registry checkout: %w", err)
	}
	return s.writeState(gitCacheState{LastFetch: s.now().UTC(), Reference: reference.String()})
}

func (s *GitSource) update(ctx context.Context, reference string) error {
	repository, err := git.PlainOpen(s.config.checkoutPath())
	if err != nil {
		return fmt.Errorf("open cached Git registry: %w", err)
	}
	targetReference := plumbing.ReferenceName("refs/archbase/cache-target")
	refspec := gitconfig.RefSpec("+" + reference + ":" + targetReference.String())
	err = repository.FetchContext(ctx, &git.FetchOptions{
		RemoteName: "origin",
		RefSpecs:   []gitconfig.RefSpec{refspec},
		Force:      true,
		Tags:       git.NoTags,
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("fetch registry: %w", err)
	}
	target, err := repository.Reference(targetReference, true)
	if err != nil {
		return fmt.Errorf("resolve fetched registry ref: %w", err)
	}
	commitHash, err := peelCommit(repository, target.Hash())
	if err != nil {
		return fmt.Errorf("resolve registry commit: %w", err)
	}
	worktree, err := repository.Worktree()
	if err != nil {
		return fmt.Errorf("open registry worktree: %w", err)
	}
	if err := worktree.Reset(&git.ResetOptions{Mode: git.HardReset, Commit: commitHash}); err != nil {
		return fmt.Errorf("reset registry checkout: %w", err)
	}
	return s.writeState(gitCacheState{LastFetch: s.now().UTC(), Reference: reference})
}

func resolveRemoteReference(ctx context.Context, remoteURL, requested string) (plumbing.ReferenceName, error) {
	remote := git.NewRemote(memory.NewStorage(), &gitconfig.RemoteConfig{Name: "origin", URLs: []string{remoteURL}})
	references, err := remote.ListContext(ctx, &git.ListOptions{})
	if err != nil {
		return "", err
	}
	candidates := []plumbing.ReferenceName{plumbing.ReferenceName(requested)}
	if !strings.HasPrefix(requested, "refs/") {
		candidates = []plumbing.ReferenceName{
			plumbing.NewBranchReferenceName(requested),
			plumbing.NewTagReferenceName(requested),
		}
	}
	for _, candidate := range candidates {
		for _, reference := range references {
			if reference.Name() == candidate {
				return candidate, nil
			}
		}
	}
	return "", fmt.Errorf("branch or tag %q was not found", requested)
}

func peelCommit(repository *git.Repository, hash plumbing.Hash) (plumbing.Hash, error) {
	if _, err := repository.CommitObject(hash); err == nil {
		return hash, nil
	}
	tag, err := repository.TagObject(hash)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return peelTag(repository, tag)
}

func peelTag(repository *git.Repository, tag *object.Tag) (plumbing.Hash, error) {
	if _, err := repository.CommitObject(tag.Target); err == nil {
		return tag.Target, nil
	}
	nested, err := repository.TagObject(tag.Target)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	return peelTag(repository, nested)
}

func directoryExists(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink == 0 && info.IsDir()
}
