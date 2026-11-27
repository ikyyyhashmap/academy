package catalog

import (
	"context"
	"encoding/json"
	"fmt"

	"academy/internal/db"
)

// SyncBundle upserts all validated catalog entities and logs a sync_runs record.
func SyncBundle(ctx context.Context, q *db.Queries, b *Bundle, commitSHA, trigger string) error {
	if commitSHA == "" {
		commitSHA = "local-dev"
	}

	for _, rm := range b.Roadmaps {
		specJSON, err := json.Marshal(rm)
		if err != nil {
			return err
		}
		if err := q.UpsertRoadmap(ctx, db.UpsertRoadmapParams{
			Slug:        rm.Slug,
			Title:       rm.Title,
			Track:       rm.Track,
			Description: rm.Description,
			SpecJson:    specJSON,
			CommitSha:   commitSHA,
		}); err != nil {
			return fmt.Errorf("upsert roadmap %s: %w", rm.Slug, err)
		}
	}

	for _, u := range b.Units {
		specJSON, err := json.Marshal(u)
		if err != nil {
			return err
		}
		tags := u.Tags
		if tags == nil {
			tags = []string{}
		}
		if err := q.UpsertUnit(ctx, db.UpsertUnitParams{
			Slug:       u.Slug,
			Title:      u.Title,
			Source:     u.Source,
			CourseName: u.CourseName,
			Mode:       u.Mode,
			Category:   u.Category,
			Difficulty: u.Difficulty,
			Points:     int32(u.Points),
			Tags:       tags,
			Markdown:   u.Markdown,
			SpecJson:   specJSON,
			CommitSha:  commitSHA,
		}); err != nil {
			return fmt.Errorf("upsert unit %s: %w", u.Slug, err)
		}
	}

	for _, ex := range b.Exams {
		tasksJSON, err := json.Marshal(ex.Tasks)
		if err != nil {
			return err
		}
		if err := q.UpsertExam(ctx, db.UpsertExamParams{
			ID:                   ex.Slug,
			Title:                ex.Title,
			Description:          ex.Description,
			DurationMinutes:      int32(ex.DurationMinutes),
			PinCommitSha:         ex.PinCommitSHA,
			InstructionsMarkdown: ex.Instructions,
			TasksJson:            tasksJSON,
			CommitSha:            commitSHA,
		}); err != nil {
			return fmt.Errorf("upsert exam %s: %w", ex.Slug, err)
		}
	}

	for _, p := range b.BlogPosts {
		tags := p.Tags
		if tags == nil {
			tags = []string{}
		}
		if err := q.UpsertBlogPost(ctx, db.UpsertBlogPostParams{
			Slug:           p.Slug,
			Title:          p.Title,
			Kind:           p.Kind,
			Author:         p.Author,
			PublishedAt:    p.PublishedAt,
			ReadMinutes:    int32(p.ReadMinutes),
			Tags:           tags,
			LinkedUnitSlug: p.LinkedUnitSlug,
			Summary:        p.Summary,
			Markdown:       p.Markdown,
			CommitSha:      commitSHA,
		}); err != nil {
			return fmt.Errorf("upsert blog post %s: %w", p.Slug, err)
		}
	}

	summary := fmt.Sprintf("Synced %d roadmaps, %d units, %d exams, %d blog posts",
		len(b.Roadmaps), len(b.Units), len(b.Exams), len(b.BlogPosts))

	return q.InsertSyncRun(ctx, db.InsertSyncRunParams{
		CommitSha:     commitSHA,
		TriggerSource: trigger,
		Status:        "ok",
		Summary:       summary,
	})
}
