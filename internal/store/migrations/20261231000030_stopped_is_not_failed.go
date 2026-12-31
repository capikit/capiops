package migrations

import (
	"context"

	"github.com/uptrace/bun"
)

// A host where somebody stopped an execution was a failed one, that only the
// text of its error told apart. Now it has a state of its own.
func init() {
	turn := func(was, is string) string {
		return `UPDATE runs SET summary = json_set(summary, '$.hosts', json((
			SELECT json_group_array(json(CASE WHEN json_extract(value, '$.error') = 'interrupted'
				THEN json_set(json_remove(value, '$.` + was + `'), '$.` + is + `', json('true')) ELSE value END))
			FROM json_each(runs.summary, '$.hosts'))))
			WHERE EXISTS (SELECT 1 FROM json_each(runs.summary, '$.hosts') WHERE json_extract(value, '$.error') = 'interrupted')`
	}
	all := func(queries ...string) func(context.Context, *bun.DB) error {
		return func(ctx context.Context, db *bun.DB) error {
			for _, q := range queries {
				if _, err := db.NewRaw(q).Exec(ctx); err != nil {
					return err
				}
			}
			return nil
		}
	}
	Project.MustRegister(
		all(turn("failed", "stopped"), `UPDATE events SET data = json_set(data, '$.stopped', json('true')) WHERE json_extract(data, '$.error') = 'interrupted'`),
		all(turn("stopped", "failed"), `UPDATE events SET data = json_remove(data, '$.stopped') WHERE json_extract(data, '$.stopped')`),
	)
}
