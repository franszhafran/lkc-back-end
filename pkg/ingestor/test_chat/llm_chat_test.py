#!/usr/bin/env python3
"""
Interactive LLM Chat Test Client
Tests the /llm/chat and /llm/chat/status endpoints
"""

import requests
import time
import json
import sys
from typing import Optional, List, Dict, Any

BASE_URL = "http://localhost:8080"

class LLMChatClient:
    def __init__(self, base_url: str = BASE_URL):
        self.base_url = base_url

    def submit_query(self,
                    query: str,
                    private_doc_ids: Optional[List[str]] = None,
                    public_doc_ids: Optional[List[str]] = None) -> str:
        """Submit a query and return task_id"""
        url = f"{self.base_url}/llm/chat"

        payload: Dict[str, Any] = {
            "query": query
        }

        if private_doc_ids:
            payload["private_document_ids"] = private_doc_ids

        if public_doc_ids:
            payload["public_document_ids"] = public_doc_ids

        try:
            response = requests.post(url, json=payload, timeout=30)
            response.raise_for_status()

            data = response.json()

            if not data.get("success"):
                raise Exception(f"API returned failure: {data.get('message', 'Unknown error')}")

            task_id = data.get("data", {}).get("task_id")
            if not task_id:
                raise Exception("No task_id in response")

            return task_id

        except requests.exceptions.RequestException as e:
            raise Exception(f"Failed to submit query: {e}")

    def get_status(self, task_id: str) -> Dict[str, Any]:
        """Get task status"""
        url = f"{self.base_url}/llm/chat/status/{task_id}"

        try:
            response = requests.get(url, timeout=30)
            response.raise_for_status()

            data = response.json()

            if not data.get("success"):
                raise Exception(f"API returned failure: {data.get('message', 'Unknown error')}")

            return data.get("data", {})

        except requests.exceptions.RequestException as e:
            raise Exception(f"Failed to get status: {e}")

    def poll_until_complete(self,
                          task_id: str,
                          poll_interval: int = 2,
                          max_wait: int = 120) -> Dict[str, Any]:
        """Poll until task completes or times out"""
        start_time = time.time()

        print(f"\nPolling task {task_id}...")
        print(f"Max wait time: {max_wait}s, Poll interval: {poll_interval}s")
        print("-" * 60)

        while True:
            elapsed = time.time() - start_time

            if elapsed > max_wait:
                raise Exception(f"Timeout: Task did not complete within {max_wait}s")

            try:
                status_data = self.get_status(task_id)
                status = status_data.get("status")

                print(f"[{elapsed:.1f}s] Status: {status}")

                if status == "completed":
                    print("-" * 60)
                    print("Task completed successfully!")
                    return status_data

                elif status == "error":
                    error = status_data.get("error", "Unknown error")
                    raise Exception(f"Task failed: {error}")

                elif status in ["pending", "processing"]:
                    time.sleep(poll_interval)
                    continue

                else:
                    raise Exception(f"Unknown status: {status}")

            except Exception as e:
                if "Task failed:" in str(e) or "Timeout:" in str(e) or "Unknown status:" in str(e):
                    raise
                print(f"Error polling status: {e}")
                time.sleep(poll_interval)

    def display_result(self, status_data: Dict[str, Any]):
        """Pretty print the result"""
        result = status_data.get("result", {})

        if not result:
            print("\nNo result data available")
            return

        print("\n" + "=" * 60)
        print("ANSWER")
        print("=" * 60)
        answer = result.get("answer", "No answer provided")
        print(answer)

        # Display sources
        sources = result.get("sources", [])
        if sources:
            print("\n" + "=" * 60)
            print(f"INTERNAL SOURCES ({len(sources)})")
            print("=" * 60)
            for i, source in enumerate(sources, 1):
                doc_name = source.get("document_name", "Unknown")
                score = source.get("score", 0.0)
                content = source.get("content", "")

                print(f"\n{i}. {doc_name} (score: {score:.4f})")
                print(f"   {content[:200]}..." if len(content) > 200 else f"   {content}")

        # Display web sources
        web_sources = result.get("web_sources", [])
        if web_sources:
            print("\n" + "=" * 60)
            print(f"WEB SOURCES ({len(web_sources)})")
            print("=" * 60)
            for i, source in enumerate(web_sources, 1):
                title = source.get("title", "Unknown")
                url = source.get("url", "")
                print(f"{i}. {title}")
                print(f"   {url}")

        # Display metadata
        metadata = result.get("metadata", {})
        if metadata:
            print("\n" + "=" * 60)
            print("METADATA")
            print("=" * 60)
            print(f"Internal Results: {metadata.get('num_internal_results', 0)}")
            print(f"Web Results: {metadata.get('num_web_results', 0)}")
            print(f"Web Search Triggered: {metadata.get('web_search_triggered', False)}")
            print(f"Processing Time: {metadata.get('processing_time', 0):.2f}s")

            hyde_answer = metadata.get("hyde_answer", "")
            if hyde_answer:
                print(f"\nHyDE Answer: {hyde_answer[:200]}..." if len(hyde_answer) > 200 else f"\nHyDE Answer: {hyde_answer}")

        print("\n" + "=" * 60)


def print_header():
    """Print header"""
    print("\n" + "=" * 60)
    print("LLM Chat Interactive Test Client")
    print("=" * 60)


def print_menu():
    """Print menu options"""
    print("\nOptions:")
    print("1. Submit new query")
    print("2. Check existing task status")
    print("3. Quick test - Simple query")
    print("4. Quick test - Query with all public documents")
    print("5. Exit")
    print("-" * 60)


def get_input(prompt: str) -> str:
    """Get user input with prompt"""
    try:
        return input(prompt).strip()
    except (KeyboardInterrupt, EOFError):
        print("\n\nExiting...")
        sys.exit(0)


def submit_new_query(client: LLMChatClient):
    """Interactive query submission"""
    print("\n--- Submit New Query ---")

    query = get_input("Enter your query: ")
    if not query:
        print("Error: Query cannot be empty")
        return

    print("\nDocument selection:")
    print("1. No documents (web search only)")
    print("2. All public documents")
    print("3. Specific private document IDs")
    print("4. Specific public document IDs")
    print("5. Mixed (both private and public)")

    doc_choice = get_input("Choose option (1-5): ")

    private_doc_ids = None
    public_doc_ids = None

    if doc_choice == "2":
        public_doc_ids = ["*"]
    elif doc_choice == "3":
        ids_input = get_input("Enter private document IDs (comma-separated UUIDs): ")
        if ids_input:
            private_doc_ids = [id.strip() for id in ids_input.split(",")]
    elif doc_choice == "4":
        ids_input = get_input("Enter public document IDs (comma-separated, or * for all): ")
        if ids_input:
            public_doc_ids = [id.strip() for id in ids_input.split(",")]
    elif doc_choice == "5":
        priv_input = get_input("Enter private document IDs (comma-separated UUIDs): ")
        if priv_input:
            private_doc_ids = [id.strip() for id in priv_input.split(",")]
        pub_input = get_input("Enter public document IDs (comma-separated, or * for all): ")
        if pub_input:
            public_doc_ids = [id.strip() for id in pub_input.split(",")]

    try:
        print("\nSubmitting query...")
        task_id = client.submit_query(query, private_doc_ids, public_doc_ids)
        print(f"Success! Task ID: {task_id}")

        poll_choice = get_input("\nPoll for result now? (y/n): ")
        if poll_choice.lower() == 'y':
            status_data = client.poll_until_complete(task_id)
            client.display_result(status_data)
        else:
            print(f"You can check status later with task ID: {task_id}")

    except Exception as e:
        print(f"Error: {e}")


def check_task_status(client: LLMChatClient):
    """Check status of existing task"""
    print("\n--- Check Task Status ---")

    task_id = get_input("Enter task ID: ")
    if not task_id:
        print("Error: Task ID cannot be empty")
        return

    try:
        print("\nFetching status...")
        status_data = client.get_status(task_id)
        status = status_data.get("status")

        print(f"Status: {status}")

        if status == "completed":
            client.display_result(status_data)
        elif status == "error":
            error = status_data.get("error", "Unknown error")
            print(f"Error: {error}")
        elif status in ["pending", "processing"]:
            poll_choice = get_input("\nPoll until complete? (y/n): ")
            if poll_choice.lower() == 'y':
                status_data = client.poll_until_complete(task_id)
                client.display_result(status_data)

    except Exception as e:
        print(f"Error: {e}")


def quick_test_simple(client: LLMChatClient):
    """Quick test with simple query"""
    print("\n--- Quick Test: Simple Query ---")
    query = "What is machine learning?"
    print(f"Query: {query}")
    print("Documents: None (web search only)")

    try:
        task_id = client.submit_query(query)
        print(f"\nTask ID: {task_id}")
        status_data = client.poll_until_complete(task_id)
        client.display_result(status_data)
    except Exception as e:
        print(f"Error: {e}")


def quick_test_all_public(client: LLMChatClient):
    """Quick test with all public documents"""
    print("\n--- Quick Test: All Public Documents ---")
    query = get_input("Enter your query: ")
    if not query:
        print("Error: Query cannot be empty")
        return

    print(f"Query: {query}")
    print("Documents: All public documents")

    try:
        task_id = client.submit_query(query, public_doc_ids=["*"])
        print(f"\nTask ID: {task_id}")
        status_data = client.poll_until_complete(task_id)
        client.display_result(status_data)
    except Exception as e:
        print(f"Error: {e}")


def interactive_menu():
    """Main interactive menu"""
    client = LLMChatClient()

    print_header()
    print(f"Connected to: {BASE_URL}")

    while True:
        print_menu()
        choice = get_input("Select option: ")

        if choice == "1":
            submit_new_query(client)
        elif choice == "2":
            check_task_status(client)
        elif choice == "3":
            quick_test_simple(client)
        elif choice == "4":
            quick_test_all_public(client)
        elif choice == "5":
            print("\nExiting...")
            break
        else:
            print("Invalid option, please try again")


if __name__ == "__main__":
    try:
        interactive_menu()
    except KeyboardInterrupt:
        print("\n\nExiting...")
        sys.exit(0)
