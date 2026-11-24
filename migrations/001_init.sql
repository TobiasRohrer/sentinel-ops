CREATE EXTENSION IF NOT EXISTS vector;[cite: 1]

CREATE TABLE IF NOT EXISTS agent_jobs ([cite: 1]
                                        job_id UUID PRIMARY KEY,[cite: 1]
                                        delivery_id VARCHAR(128) UNIQUE NOT NULL,[cite: 1]
    repo_name VARCHAR(255) NOT NULL,[cite: 1]
    pr_number INT NOT NULL,[cite: 1]
    status VARCHAR(32) NOT NULL, -- QUEUED, RUNNING, COMPLETED, FAILED, BUDGET_EXCEEDED[cite: 1]
    prompt_tokens INT DEFAULT 0,[cite: 1]
    completion_tokens INT DEFAULT 0,[cite: 1]
    latency_ms INT,[cite: 1]
    root_cause_summary TEXT,[cite: 1]
    created_at TIMESTAMPTZ DEFAULT NOW(),[cite: 1]
    updated_at TIMESTAMPTZ DEFAULT NOW()[cite: 1]
    );

CREATE TABLE IF NOT EXISTS runbook_chunks ([cite: 1]
                                            chunk_id UUID PRIMARY KEY,[cite: 1]
                                            doc_title VARCHAR(255) NOT NULL,[cite: 1]
    content TEXT NOT NULL,[cite: 1]
    embedding vector(1536),[cite: 1]
    metadata JSONB[cite: 1]
    );

CREATE INDEX IF NOT EXISTS idx_runbook_embedding
    ON runbook_chunks USING hnsw (embedding vector_cosine_ops);[cite: 1]