-- Why a general bot has no rank, decided once with the run that decided it: the volume conditions it
-- fails by name, 'review' while staff look at its results, 'inactive' if it could not be ranked. Empty
-- for a ranked bot and for a house bot. rank and unmet say all that listing says, and only they are
-- read; listing is written for the release before this one.
ALTER TABLE official_ratings ADD COLUMN unmet text[] NOT NULL DEFAULT '{}';

-- The runs made before this do not say why: each ladder gets a new one once the release has started.
INSERT INTO jobs (kind, key, run_at) SELECT 'official', id, now() + interval '2 minutes' FROM ladders ON CONFLICT (kind, key) DO NOTHING;
