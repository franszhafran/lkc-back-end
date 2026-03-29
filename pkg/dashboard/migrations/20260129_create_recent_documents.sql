-- +goose Up
CREATE TABLE IF NOT EXISTS recent_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    document_id UUID NOT NULL,
    accessed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT fk_user FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_document FOREIGN KEY(document_id) REFERENCES documents(id) ON DELETE CASCADE,
    CONSTRAINT unique_user_document UNIQUE(user_id, document_id)
);

CREATE INDEX IF NOT EXISTS idx_recent_documents_user_id ON recent_documents(user_id);
CREATE INDEX IF NOT EXISTS idx_recent_documents_document_id ON recent_documents(document_id);

-- +goose Down
DROP TABLE IF EXISTS recent_documents;
