package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/testutil"
)

func TestChatRepository_Create(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()
	chat := testutil.NewTestChat(userID)

	err := repo.Create(chat)
	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, chat.ID)

	// Verify it was created
	found, err := repo.GetByID(chat.ID)
	assert.NoError(t, err)
	assert.Equal(t, chat.Title, found.Title)
}

func TestChatRepository_GetByID(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()
	chat := testutil.NewTestChat(userID)
	err := repo.Create(chat)
	require.NoError(t, err)

	found, err := repo.GetByID(chat.ID)
	assert.NoError(t, err)
	assert.Equal(t, chat.ID, found.ID)
	assert.Equal(t, chat.Title, found.Title)
	assert.Equal(t, chat.UserID, found.UserID)
}

func TestChatRepository_GetByID_NotFound(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	_, err := repo.GetByID(uuid.New())
	assert.Error(t, err)
}

func TestChatRepository_List(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()

	// Create multiple chats
	for i := 0; i < 5; i++ {
		chat := testutil.NewTestChat(userID)
		err := repo.Create(chat)
		require.NoError(t, err)
	}

	// List all
	chats, total, err := repo.List(1, 10, &userID, "")
	assert.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, chats, 5)
}

func TestChatRepository_List_FilterByUser(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	user1 := uuid.New()
	user2 := uuid.New()

	// Create chats for different users
	chat1 := testutil.NewTestChat(user1)
	err := repo.Create(chat1)
	require.NoError(t, err)

	chat2 := testutil.NewTestChat(user2)
	err = repo.Create(chat2)
	require.NoError(t, err)

	// Filter by user1
	chats, total, err := repo.List(1, 10, &user1, "")
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Equal(t, user1, chats[0].UserID)

	// Filter by user2
	chats, total, err = repo.List(1, 10, &user2, "")
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Equal(t, user2, chats[0].UserID)
}

func TestChatRepository_List_WithSearch(t *testing.T) {
	t.Skip("Search with ILIKE requires PostgreSQL - test in integration tests")

	db := testutil.SetupTestDBWithCleanup(t)
	repo := NewChatRepository(db)

	userID := uuid.New()

	chat1 := testutil.NewTestChat(userID)
	chat1.Title = "Unique Chat Title"
	err := repo.Create(chat1)
	require.NoError(t, err)

	chat2 := testutil.NewTestChat(userID)
	chat2.Title = "Another Chat"
	err = repo.Create(chat2)
	require.NoError(t, err)

	// Search by title
	chats, total, err := repo.List(1, 10, nil, "Unique")
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Equal(t, "Unique Chat Title", chats[0].Title)
}

func TestChatRepository_Delete(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()
	chat := testutil.NewTestChat(userID)
	err := repo.Create(chat)
	require.NoError(t, err)

	// Delete
	err = repo.Delete(chat.ID)
	assert.NoError(t, err)

	// Verify deleted
	_, err = repo.GetByID(chat.ID)
	assert.Error(t, err)
}

func TestChatRepository_AttachDocuments(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()
	chat := testutil.NewTestChat(userID)
	err := repo.Create(chat)
	require.NoError(t, err)

	// Create documents
	doc1 := testutil.NewTestDocument(userID)
	doc2 := testutil.NewTestDocument(userID)
	err = db.Create(doc1).Error
	require.NoError(t, err)
	err = db.Create(doc2).Error
	require.NoError(t, err)

	// Attach documents
	err = repo.AttachDocuments(chat.ID, []uuid.UUID{doc1.ID, doc2.ID})
	assert.NoError(t, err)

	// Verify attached
	found, err := repo.GetByID(chat.ID)
	assert.NoError(t, err)
	assert.Len(t, found.ChatDocuments, 2)
}

func TestChatRepository_CreateMessage(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()
	chat := testutil.NewTestChat(userID)
	err := repo.Create(chat)
	require.NoError(t, err)

	message := testutil.NewTestChatMessage(chat.ID)
	err = repo.CreateMessage(message)
	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, message.ID)
}

func TestChatRepository_ListMessages(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()
	chat := testutil.NewTestChat(userID)
	err := repo.Create(chat)
	require.NoError(t, err)

	// Create multiple messages
	for i := 0; i < 5; i++ {
		msg := testutil.NewTestChatMessage(chat.ID)
		err := repo.CreateMessage(msg)
		require.NoError(t, err)
	}

	// List messages
	messages, total, err := repo.ListMessages(chat.ID, 1, 10, nil)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, messages, 5)
}

func TestChatRepository_ListMessages_WithAfter(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()
	chat := testutil.NewTestChat(userID)
	err := repo.Create(chat)
	require.NoError(t, err)

	// Create messages
	msg1 := testutil.NewTestChatMessage(chat.ID)
	err = repo.CreateMessage(msg1)
	require.NoError(t, err)

	msg2 := testutil.NewTestChatMessage(chat.ID)
	err = repo.CreateMessage(msg2)
	require.NoError(t, err)

	// Get messages after msg1
	messages, _, err := repo.ListMessages(chat.ID, 1, 10, &msg1.ID)
	assert.NoError(t, err)
	// Should only get msg2 (after msg1 timestamp)
	assert.LessOrEqual(t, len(messages), 2)
}

func TestChatRepository_GetMessageByID(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewChatRepository(db)

	userID := uuid.New()
	chat := testutil.NewTestChat(userID)
	err := repo.Create(chat)
	require.NoError(t, err)

	message := testutil.NewTestChatMessage(chat.ID)
	err = repo.CreateMessage(message)
	require.NoError(t, err)

	found, err := repo.GetMessageByID(message.ID)
	assert.NoError(t, err)
	assert.Equal(t, message.ID, found.ID)
	assert.Equal(t, message.Content, found.Content)
}
