-- +goose Up
-- +goose StatementBegin
ALTER TABLE feed RENAME TO feeds;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE feeds RENAME TO feed;
-- +goose StatementEnd
