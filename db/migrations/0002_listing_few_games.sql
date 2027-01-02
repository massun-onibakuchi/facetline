-- A bot that fails a volume condition is listed as 'few_games'. "Provisional" is said of a quick rating
-- with a large uncertainty and of nothing else. Runs made before this keep 'provisional', which no
-- reader tells apart from it.
ALTER TYPE listing ADD VALUE 'few_games';
