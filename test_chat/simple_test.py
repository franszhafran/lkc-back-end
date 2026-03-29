#!/usr/bin/env python3
"""
Simple non-interactive test script for quick testing
"""

import sys
from chat_client import ChatClient


def test_single_query():
    """Test a single query"""
    # Configuration
    base_url = "http://localhost:5000"

    # Test query - using all public documents
    query = "What is the purpose of this system?"

    print(f"Testing LKC LLM API")
    print(f"URL: {base_url}")
    print(f"Scope: All public documents")
    print(f"Note: Web search will be triggered automatically if needed")
    print(f"Query: {query}\n")

    # Create client
    client = ChatClient(base_url=base_url)

    # Send request - query all public documents
    result = client.chat(
        query,
        private_document_ids=None,
        public_document_ids=["*"]
    )

    # Display result
    if result:
        client.display_result(result)
        print("\n✅ Test completed successfully!")
        return 0
    else:
        print("\n❌ Test failed!")
        return 1


def test_requiring_web_search():
    """Test with a query that likely requires web search"""
    base_url = "http://localhost:5000"

    query = "What are the latest developments in LLMs in 2026?"

    print(f"Testing LKC LLM API with Query Requiring Web Search")
    print(f"Note: Web search will be automatically triggered")
    print(f"Query: {query}\n")

    client = ChatClient(base_url=base_url)
    result = client.chat(
        query,
        private_document_ids=None,
        public_document_ids=["*"]
    )

    if result:
        client.display_result(result)
        # Check if web search was actually triggered
        if result.get("metadata", {}).get("web_search_triggered", False):
            print("\n✅ Test completed successfully! Web search was automatically triggered.")
        else:
            print("\n✅ Test completed, but web search was not triggered (internal docs were sufficient).")
        return 0
    else:
        print("\n❌ Test failed!")
        return 1


if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "--web":
        sys.exit(test_requiring_web_search())
    else:
        sys.exit(test_single_query())
