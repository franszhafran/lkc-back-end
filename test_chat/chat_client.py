#!/usr/bin/env python3
"""
Interactive terminal chat client for testing LKC LLM API with long polling
"""

import requests
import time
import sys
from typing import Optional, Dict, Any
import json


class ChatClient:
    """Chat client for LKC LLM API"""

    def __init__(self, base_url: str = "http://localhost:5000"):
        self.base_url = base_url.rstrip("/")
        self.chat_url = f"{self.base_url}/llm/chat"
        self.status_url_template = f"{self.base_url}/llm/chat/status/{{}}"

    def send_chat(
        self,
        query: str,
        private_document_ids: Optional[list] = None,
        public_document_ids: Optional[list] = None
    ) -> Optional[str]:
        """Send chat request and return task_id"""
        payload = {
            "query": query
        }

        # Add document IDs if provided
        if private_document_ids:
            payload["private_document_ids"] = private_document_ids
        if public_document_ids:
            payload["public_document_ids"] = public_document_ids

        try:
            response = requests.post(self.chat_url, json=payload, timeout=10)
            response.raise_for_status()
            data = response.json()

            if data.get("success") and "data" in data:
                task_id = data["data"].get("task_id")
                return task_id
            else:
                print(f"❌ Error: {data.get('message', 'Unknown error')}")
                return None

        except requests.exceptions.RequestException as e:
            print(f"❌ Request failed: {e}")
            return None

    def poll_status(self, task_id: str, poll_interval: float = 1.0, max_attempts: int = 60) -> Optional[Dict[str, Any]]:
        """Poll chat status until completed or error"""
        status_url = self.status_url_template.format(task_id)

        for attempt in range(max_attempts):
            try:
                response = requests.get(status_url, timeout=10)
                response.raise_for_status()
                data = response.json()

                if data.get("success") and "data" in data:
                    status_data = data["data"]
                    status = status_data.get("status")

                    if status == "completed":
                        return status_data.get("result")
                    elif status == "error":
                        error_msg = status_data.get("error", "Unknown error")
                        print(f"❌ Task failed: {error_msg}")
                        return None
                    elif status in ["pending", "processing"]:
                        # Still processing, continue polling
                        print(".", end="", flush=True)
                        time.sleep(poll_interval)
                    else:
                        print(f"❌ Unknown status: {status}")
                        return None
                else:
                    print(f"❌ Error: {data.get('message', 'Unknown error')}")
                    return None

            except requests.exceptions.RequestException as e:
                print(f"❌ Polling failed: {e}")
                return None

        print(f"❌ Timeout: Task did not complete after {max_attempts} attempts")
        return None

    def chat(
        self,
        query: str,
        private_document_ids: Optional[list] = None,
        public_document_ids: Optional[list] = None
    ) -> Optional[Dict[str, Any]]:
        """Send chat request and poll until completed"""
        print(f"\n💭 Thinking", end="", flush=True)

        # Send chat request
        task_id = self.send_chat(query, private_document_ids, public_document_ids)
        if not task_id:
            return None

        # Poll for result
        result = self.poll_status(task_id)
        print()  # New line after polling dots

        return result

    def display_result(self, result: Dict[str, Any]):
        """Display chat result in a readable format"""
        if not result:
            return

        # Display answer
        answer = result.get("answer", "No answer provided")
        print(f"\n🤖 Answer:\n{answer}\n")

        # Display sources
        sources = result.get("sources", [])
        if sources:
            print("📚 Sources:")
            for i, source in enumerate(sources, 1):
                doc_name = source.get("document_name", "Unknown")
                score = source.get("score", 0)
                content_preview = source.get("content", "")[:100]
                print(f"  {i}. {doc_name} (score: {score:.3f})")
                print(f"     {content_preview}...")

        # Display web sources
        web_sources = result.get("web_sources", [])
        if web_sources:
            print("\n🌐 Web Sources:")
            for i, source in enumerate(web_sources, 1):
                title = source.get("title", "Unknown")
                url = source.get("url", "")
                print(f"  {i}. {title}")
                print(f"     {url}")

        # Display metadata
        metadata = result.get("metadata", {})
        if metadata:
            print("\nℹ️  Metadata:")
            print(f"  Internal results: {metadata.get('num_internal_results', 0)}")
            print(f"  Web results: {metadata.get('num_web_results', 0)}")
            if metadata.get('web_search_triggered', False):
                print(f"  🌐 Web search: Automatically triggered")
            print(f"  Processing time: {metadata.get('processing_time', 0):.2f}s")
            hyde = metadata.get('hyde_answer', '')
            if hyde:
                print(f"  HyDe: {hyde[:80]}...")


def main():
    """Main interactive chat loop"""
    print("=" * 60)
    print("  LKC LLM Chat Client - Interactive Terminal Testing")
    print("=" * 60)

    # Configuration
    base_url = input("Enter API base URL (default: http://localhost:5000): ").strip()
    if not base_url:
        base_url = "http://localhost:5000"

    # Document scope configuration
    print("\nDocument scope options:")
    print("  1. All public documents only")
    print("  2. Specific private document(s)")
    print("  3. Specific private + all public")
    print("  4. Specific document IDs (private or public)")
    scope_choice = input("Choose scope (1-4, default: 1): ").strip()

    private_doc_ids = None
    public_doc_ids = None

    if scope_choice == "2":
        doc_ids = input("Enter private document IDs (comma-separated): ").strip()
        if doc_ids:
            private_doc_ids = [id.strip() for id in doc_ids.split(",")]
    elif scope_choice == "3":
        doc_ids = input("Enter private document IDs (comma-separated): ").strip()
        if doc_ids:
            private_doc_ids = [id.strip() for id in doc_ids.split(",")]
        public_doc_ids = ["*"]
    elif scope_choice == "4":
        doc_ids = input("Enter document IDs (comma-separated): ").strip()
        if doc_ids:
            # Ask if these are private or public
            is_private = input("Are these private documents? (y/n, default: y): ").strip().lower()
            doc_list = [id.strip() for id in doc_ids.split(",")]
            if is_private != "n":
                private_doc_ids = doc_list
            else:
                public_doc_ids = doc_list
    else:
        # Default: all public
        public_doc_ids = ["*"]

    # Create client
    client = ChatClient(base_url=base_url)

    print("\n" + "=" * 60)
    print("Chat started! Type your questions below.")
    print("Commands:")
    print("  /scope - Change document scope")
    print("  /clear - Clear screen")
    print("  /quit or /exit - Exit chat")
    print("=" * 60)
    print(f"\nCurrent scope:")
    if private_doc_ids:
        print(f"  Private docs: {', '.join(private_doc_ids)}")
    if public_doc_ids:
        print(f"  Public docs: {'All' if public_doc_ids == ['*'] else ', '.join(public_doc_ids)}")
    print(f"\nNote: Web search will be triggered automatically if internal results are insufficient.")
    print()

    try:
        while True:
            # Get user input
            query = input(f"\nYou: ").strip()

            if not query:
                continue

            # Handle commands
            if query.lower() in ["/quit", "/exit"]:
                print("\n👋 Goodbye!")
                break
            elif query.lower() == "/scope":
                # Reconfigure scope
                print("\nDocument scope options:")
                print("  1. All public documents only")
                print("  2. Specific private document(s)")
                print("  3. Specific private + all public")
                print("  4. Specific document IDs")
                scope_choice = input("Choose scope (1-4): ").strip()

                private_doc_ids = None
                public_doc_ids = None

                if scope_choice == "2":
                    doc_ids = input("Enter private document IDs (comma-separated): ").strip()
                    if doc_ids:
                        private_doc_ids = [id.strip() for id in doc_ids.split(",")]
                elif scope_choice == "3":
                    doc_ids = input("Enter private document IDs (comma-separated): ").strip()
                    if doc_ids:
                        private_doc_ids = [id.strip() for id in doc_ids.split(",")]
                    public_doc_ids = ["*"]
                elif scope_choice == "4":
                    doc_ids = input("Enter document IDs (comma-separated): ").strip()
                    if doc_ids:
                        is_private = input("Are these private documents? (y/n, default: y): ").strip().lower()
                        doc_list = [id.strip() for id in doc_ids.split(",")]
                        if is_private != "n":
                            private_doc_ids = doc_list
                        else:
                            public_doc_ids = doc_list
                else:
                    public_doc_ids = ["*"]

                print(f"\n✓ Scope updated:")
                if private_doc_ids:
                    print(f"  Private docs: {', '.join(private_doc_ids)}")
                if public_doc_ids:
                    print(f"  Public docs: {'All' if public_doc_ids == ['*'] else ', '.join(public_doc_ids)}")
                continue
            elif query.lower() == "/clear":
                import os
                os.system('clear' if os.name != 'nt' else 'cls')
                continue

            # Send chat request
            result = client.chat(
                query,
                private_document_ids=private_doc_ids,
                public_document_ids=public_doc_ids
            )

            # Display result
            if result:
                client.display_result(result)
            else:
                print("❌ Failed to get response")

    except KeyboardInterrupt:
        print("\n\n👋 Interrupted. Goodbye!")
        sys.exit(0)


if __name__ == "__main__":
    main()
