# LKC LLM Chat Client - Testing Tools

Terminal-based chat clients for testing the LKC LLM API with long polling.

## Files

- **chat_client.py** - Interactive chat client with terminal UI
- **simple_test.py** - Non-interactive test script for quick testing

## Prerequisites

Make sure the LKC LLM API is running:

```bash
# From project root
uvicorn app.main:app --reload --host 0.0.0.0 --port 5000
```

## Usage

### Interactive Chat Client

Start an interactive chat session:

```bash
python scripts/test_chat/chat_client.py
```

Or make it executable:

```bash
chmod +x scripts/test_chat/chat_client.py
./scripts/test_chat/chat_client.py
```

**Features:**
- Interactive Q&A loop
- Real-time polling with progress indicator
- Pretty-printed responses with sources
- Metadata display (HyDe answer, processing time, scores)
- **Automatic web search** - System intelligently triggers DuckDuckGo search when internal documents are insufficient

**Commands during chat:**
- `/scope` - Change document scope (private/public documents)
- `/clear` - Clear screen
- `/quit` or `/exit` - Exit chat

### Simple Test Script

Run a quick single-query test:

```bash
python scripts/test_chat/simple_test.py
```

Test with a query that likely triggers automatic web search:

```bash
python scripts/test_chat/simple_test.py --web
```

This tests with a query about recent events (2026) that will likely trigger automatic web search since internal documents won't have current information.

## Configuration

When starting the interactive client, you'll be prompted for:
- **API Base URL** (default: `http://localhost:5000`)
- **Document Scope** - Choose from:
  1. All public documents only
  2. Specific private document(s)
  3. Specific private + all public
  4. Specific document IDs

You can also modify these directly in the scripts.

## Example Session

```
==============================================================
  LKC LLM Chat Client - Interactive Terminal Testing
==============================================================
Enter API base URL (default: http://localhost:5000):

Document scope options:
  1. All public documents only
  2. Specific private document(s)
  3. Specific private + all public
  4. Specific document IDs (private or public)
Choose scope (1-4, default: 1):

==============================================================
Chat started! Type your questions below.
Commands:
  /scope - Change document scope
  /clear - Clear screen
  /quit or /exit - Exit chat
==============================================================

Current scope:
  Public docs: All

Note: Web search will be triggered automatically if internal results are insufficient.

You: What is RAG?

💭 Thinking...........

🤖 Answer:
RAG stands for Retrieval Augmented Generation...

📚 Sources:
  1. introduction.pdf (score: 0.856)
     RAG is a technique that combines retrieval...

ℹ️  Metadata:
  Internal results: 5
  Web results: 0
  Processing time: 3.45s
  HyDe: Retrieval Augmented Generation (RAG) is an AI technique that enhances...

# Example with automatic web search trigger:
You: What are the latest AI developments in January 2026?

💭 Thinking...........

ℹ️  Metadata:
  Internal results: 1
  Web results: 5
  🌐 Web search: Automatically triggered
  Processing time: 4.23s
```

## Long Polling Flow

The client handles the long polling pattern automatically:

1. **POST** `/llm/chat` → Get `task_id`
2. **Poll** `GET /llm/chat/status/{task_id}` every 1 second
3. Handle status responses:
   - `pending` - Task queued, continue polling
   - `processing` - Task running, continue polling
   - `completed` - Display result
   - `error` - Show error message

The polling shows dots (`.....`) as progress indicator.

## Automatic Web Search

The system intelligently decides when to use web search:

**Web search is automatically triggered when:**
1. No internal results are found
2. Fewer than 2 internal results are available
3. All internal results have low relevance scores (< 0.3)

**Configuration:**
These thresholds can be adjusted in `.env`:
```bash
WEB_SEARCH_AUTO_TRIGGER=true      # Enable/disable automatic web search
WEB_SEARCH_MIN_RESULTS=2          # Minimum internal results threshold
WEB_SEARCH_MIN_SCORE=0.3          # Minimum relevance score threshold
```

The metadata in responses includes `web_search_triggered` to indicate if web search was used.

## Customization

Edit the scripts to customize:
- `poll_interval` - Time between polls (default: 1.0 seconds)
- `max_attempts` - Max polling attempts (default: 60)
- `base_url` - API endpoint
- `private_document_ids` - List of private document IDs to query
- `public_document_ids` - List of public document IDs (or `["*"]` for all)

## Troubleshooting

**Connection refused:**
```
❌ Request failed: HTTPConnectionPool...
```
→ Make sure the API is running on the specified URL

**Timeout:**
```
❌ Timeout: Task did not complete after 60 attempts
```
→ The LLM is taking too long. Check API logs or increase `max_attempts`

**401/403 errors:**
→ Check if authentication is enabled in your API configuration

## Dependencies

The scripts use only standard library + `requests`:

```bash
pip install requests
# or
uv pip install requests
```
