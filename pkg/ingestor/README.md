# LKC Ingestor Worker

The ingestor worker consumes document IDs from RabbitMQ and processes them through the external AI service for embedding generation and vector storage.

## Overview

```
RabbitMQ Queue → Worker → Fetch Document → Call AI Service → Update Status
                    ↓                           ↓
               PostgreSQL                   External AI
                                        (Embeddings, Milvus)
```

## Architecture

The ingestor is organized into modules:

```
pkg/ingestor/
├── main.go                  # Entry point
├── config/                  # Configuration
├── worker/                  # Worker implementation
├── processor/               # Document processing logic
└── ai/                      # AI service HTTP client
```

## Components

### 1. Worker (`worker/worker.go`)
- Manages multiple worker threads
- Consumes messages from RabbitMQ
- Delegates processing to document processor
- Handles errors and retries

### 2. Document Processor (`processor/document_processor.go`)
- Fetches document from PostgreSQL
- Updates status to `processing`
- Prepares document data for AI service
- Calls AI service
- Updates status to `ready` or `failed`

### 3. AI Client (`ai/client.go`)
- HTTP client for external AI service
- Sends document content and file references
- Handles authentication with API key
- 5-minute timeout for long processing

### 4. Queue Consumer (`lib/queue/consumer.go`)
- Consumes messages from RabbitMQ
- Manual acknowledgment
- Requeues on error
- Graceful error handling

## Configuration

Create `.env` file:

```env
# PostgreSQL
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=lkc_user
POSTGRES_PASSWORD=lkc_password
POSTGRES_DB_NAME=lkc_db

# RabbitMQ
RABBITMQ_URL=amqp://guest:guest@localhost:5672/
RABBITMQ_QUEUE=document_processing
RABBITMQ_EXCHANGE=lkc

# AI Service
AI_SERVICE_URL=http://localhost:5000
AI_SERVICE_KEY=your-api-key

# Worker
WORKER_THREADS=4
```

## Running the Worker

### Development

```bash
cd pkg/ingestor
cp .env.example .env
# Edit .env with your settings
go run main.go
```

### Production

```bash
cd pkg/ingestor
go build -o lkc-ingestor
./lkc-ingestor
```

## How It Works

### 1. Document Creation (API Server)
```go
POST /api/v1/documents
→ Save to PostgreSQL (status: processing)
→ Publish document_id to RabbitMQ
```

### 2. Worker Consumption
```go
Worker consumes message from queue
→ Fetch document from database
→ Prepare document data + file paths
→ Call AI service
→ Update document status
→ ACK message
```

### 3. AI Service Request
```json
POST {AI_SERVICE_URL}/process-document
{
  "document_id": "uuid",
  "title": "Document Title",
  "content": "Document content...",
  "file_ids": ["uuid1", "uuid2"],
  "file_paths": ["path/to/file1", "path/to/file2"],
  "tags": ["tag1", "tag2"],
  "metadata": {}
}
```

### 4. AI Service Response
```json
{
  "success": true,
  "message": "Document processed successfully"
}
```

### 5. Status Updates
- `processing` - Initial state when document created
- `ready` - AI service processed successfully
- `failed` - AI service failed or error occurred

## Error Handling

### Recoverable Errors (Requeued)
- Network timeouts to AI service
- Temporary database connection issues
- AI service temporarily unavailable

### Non-recoverable Errors (Not Requeued)
- Document not found
- Invalid document data
- AI service returned permanent error

### Status Tracking
Failed documents include `error_message` field:
```json
{
  "status": "failed",
  "error_message": "AI service returned error: 500 - Internal Server Error"
}
```

## Worker Threads

The worker runs multiple threads (default: 4) to process documents concurrently:

```go
WORKER_THREADS=4  // Processes 4 documents simultaneously
```

Adjust based on:
- AI service capacity
- Database connection pool
- Server resources

## Monitoring

### Logs
```bash
# Worker startup
INFO: Starting LKC Ingestor Worker...
INFO: Connected to PostgreSQL
INFO: Connected to RabbitMQ
INFO: AI service is healthy
INFO: Starting worker with 4 threads...

# Processing
INFO: Worker #1 processing document: uuid-123
INFO: Processing document: uuid-123 - Document Title
INFO: Calling AI service for document: uuid-123
INFO: Successfully processed document: uuid-123

# Errors
ERROR: Failed to process document uuid-456: AI service timeout
ERROR: AI service processing failed: connection refused
```

### Health Checks

The worker checks AI service health on startup:
```bash
GET {AI_SERVICE_URL}/health
```

## Graceful Shutdown

The worker handles SIGTERM and SIGINT:
```bash
# Send shutdown signal
kill -TERM <pid>

# Worker logs
INFO: Received shutdown signal, cleaning up...
INFO: Closing RabbitMQ connection
INFO: Closing PostgreSQL connection
```

Current processing will complete before shutdown.

## Deployment

### Systemd Service

Create `/etc/systemd/system/lkc-ingestor.service`:

```ini
[Unit]
Description=LKC Ingestor Worker
After=network.target postgresql.service rabbitmq-server.service

[Service]
Type=simple
User=lkc
WorkingDirectory=/opt/lkc/ingestor
EnvironmentFile=/opt/lkc/ingestor/.env
ExecStart=/opt/lkc/ingestor/lkc-ingestor
Restart=on-failure
RestartSec=10s

[Install]
WantedBy=multi-user.target
```

### Docker

```dockerfile
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN cd pkg/ingestor && go build -o lkc-ingestor

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/pkg/ingestor/lkc-ingestor .
COPY --from=builder /app/pkg/ingestor/.env .
CMD ["./lkc-ingestor"]
```

## Testing

### Manual Test

1. Start the worker:
```bash
go run main.go
```

2. Create a document via API (in another terminal):
```bash
curl -X POST http://localhost:8080/api/v1/documents \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Document",
    "content": "Test content"
  }'
```

3. Check worker logs for processing

4. Verify document status:
```bash
curl http://localhost:8080/api/v1/documents/{id}/status \
  -H "Authorization: Bearer $TOKEN"
```

## Troubleshooting

**Worker not consuming messages:**
- Check RabbitMQ connection
- Verify queue name matches publisher
- Check worker has queue permissions

**AI service calls failing:**
- Verify AI_SERVICE_URL is reachable
- Check API key is correct
- Review AI service logs

**Document stuck in processing:**
- Check worker logs for errors
- Verify message was ACKed/NACKed
- Check if worker threads are blocked

**High CPU usage:**
- Reduce WORKER_THREADS
- Check for infinite retry loops
- Review AI service response times

## API Service Integration

The AI service should implement:

### POST /process-document
```json
Request:
{
  "document_id": "uuid",
  "title": "string",
  "content": "string",
  "file_ids": ["uuid"],
  "file_paths": ["string"],
  "tags": ["string"],
  "metadata": {}
}

Response:
{
  "success": true|false,
  "message": "string",
  "error_message": "string (optional)"
}
```

### GET /health
```json
Response: 200 OK
```

The AI service should:
1. Read files from provided paths
2. Extract text/content
3. Generate embeddings
4. Store in Milvus vector database
5. Set up RAG context
6. Return success/failure

## Performance

Typical processing times:
- Small text document: 2-5 seconds
- Document with PDF: 10-30 seconds
- Large documents: 1-2 minutes

Throughput (4 workers):
- ~48-240 documents/minute (small docs)
- ~8-24 documents/minute (medium docs)

## Future Improvements

- [ ] Dead letter queue for failed messages
- [ ] Metrics/Prometheus integration
- [ ] Retry backoff strategy
- [ ] Batch processing support
- [ ] Document priority queues
- [ ] Worker auto-scaling
