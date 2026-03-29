package database

import (
  "github.com/franszhafran/lkc-back-end/lib/models"
  "github.com/google/uuid"
  "gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
  if err := db.AutoMigrate(
    &models.User{},
    &models.Role{},
    &models.Permission{},
    &models.UserRole{},
    &models.RolePermission{},
    &models.Document{},
    &models.Chat{},
    &models.ChatDocument{},
    &models.ChatMessage{},
    &models.LLMChatTask{},
    &models.Outbox{},
  ); err != nil {
    return err
  }

  // Add custom indexes for better query performance
  return createCustomIndexes(db)
}

func createCustomIndexes(db *gorm.DB) error {

  // Ensure documents.is_public exists for older databases
  if err := migrateDocumentsIsPublic(db); err != nil {
    return err
  }

  // Composite index for documents (created_by, created_at DESC) for user document listing
  if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_documents_created_by_created_at ON documents (created_by, created_at DESC)").Error; err != nil {
    return err
  }

  // Composite index for documents (status, created_at DESC) for status filtering
  if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_documents_status_created_at ON documents (status, created_at DESC)").Error; err != nil {
    return err
  }

  // Index for public document listing
  if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_documents_is_public_created_at ON documents (is_public, created_at DESC)").Error; err != nil {
    return err
  }

  // Index for chats (user_id, created_at DESC)
  if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_chats_user_id_created_at ON chats (user_id, created_at DESC)").Error; err != nil {
    return err
  }

  // Index for chat_messages (chat_id, created_at)
  if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_chat_messages_chat_id_created_at ON chat_messages (chat_id, created_at)").Error; err != nil {
    return err
  }

  // Index for llm_chat_tasks (status, created_at) for task polling
  if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_llm_chat_tasks_status_created_at ON llm_chat_tasks (status, created_at DESC)").Error; err != nil {
    return err
  }

  // Add migration for new chat session integration columns
  if err := migrateLLMChatTasksForSessions(db); err != nil {
    return err
  }

  return nil
}

// migrateDocumentsIsPublic adds is_public column if it doesn't exist (for older DBs)
func migrateDocumentsIsPublic(db *gorm.DB) error {
  return db.Exec(`
    DO $$
    BEGIN
      IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name='documents' AND column_name='is_public'
      ) THEN
        ALTER TABLE documents ADD COLUMN is_public boolean DEFAULT false;
        CREATE INDEX IF NOT EXISTS idx_documents_is_public ON documents (is_public);
      END IF;
    END $$;
  `).Error
}

// migrateLLMChatTasksForSessions adds chat_id and assistant_saved columns if they don't exist
func migrateLLMChatTasksForSessions(db *gorm.DB) error {
  // Add chat_id column if it doesn't exist
  if err := db.Exec(`
    DO $$
    BEGIN
      IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name='llm_chat_tasks' AND column_name='chat_id'
      ) THEN
        ALTER TABLE llm_chat_tasks ADD COLUMN chat_id uuid;
        CREATE INDEX IF NOT EXISTS idx_llm_chat_tasks_chat_id ON llm_chat_tasks (chat_id);
      END IF;
    END $$;
  `).Error; err != nil {
    return err
  }

  // Add assistant_saved column if it doesn't exist
  if err := db.Exec(`
    DO $$
    BEGIN
      IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name='llm_chat_tasks' AND column_name='assistant_saved'
      ) THEN
        ALTER TABLE llm_chat_tasks ADD COLUMN assistant_saved boolean DEFAULT false;
      END IF;
    END $$;
  `).Error; err != nil {
    return err
  }

  return nil
}

func SeedInitialData(db *gorm.DB) error {
  // Seed default roles
  roles := []models.Role{
    {
      Name:        "admin",
      Description: "Full system access",
    },
    {
      Name:        "member",
      Description: "Standard user access",
    },
  }

  for _, role := range roles {
    if err := db.Where("name = ?", role.Name).FirstOrCreate(&role).Error; err != nil {
      return err
    }
  }

  // Seed default permissions
  permissions := []models.Permission{
    {Name: "users.manage", Description: "Manage users", Category: "users"},
    {Name: "users.read", Description: "Read users", Category: "users"},
    {Name: "documents.manage", Description: "Manage all documents", Category: "documents"},
    {Name: "documents.read", Description: "Read documents", Category: "documents"},
    {Name: "documents.create", Description: "Create documents", Category: "documents"},
    {Name: "documents.delete", Description: "Delete documents", Category: "documents"},
    {Name: "files.manage", Description: "Manage all files", Category: "files"},
    {Name: "files.read", Description: "Read files", Category: "files"},
    {Name: "files.upload", Description: "Upload files", Category: "files"},
    {Name: "files.delete", Description: "Delete files", Category: "files"},
    {Name: "chats.create", Description: "Create chats", Category: "chats"},
    {Name: "chats.read", Description: "Read chats", Category: "chats"},
    {Name: "chats.delete", Description: "Delete chats", Category: "chats"},
    {Name: "roles.manage", Description: "Manage roles", Category: "roles"},
    {Name: "roles.read", Description: "Read roles", Category: "roles"},
    {Name: "permissions.read", Description: "Read permissions", Category: "permissions"},
  }

  for _, perm := range permissions {
    if err := db.Where("name = ?", perm.Name).FirstOrCreate(&perm).Error; err != nil {
      return err
    }
  }

  // Seed default admin user for development
  if err := seedDefaultUser(db); err != nil {
    return err
  }

  return nil
}

// seedDefaultUser creates a default admin user for development
func seedDefaultUser(db *gorm.DB) error {
  // Check if user already exists
  var existingUser models.User
  if err := db.Where("email = ?", "admin@dev.local").First(&existingUser).Error; err == nil {
    // User already exists
    return nil
  }

  // Create default admin user
  adminUser := models.User{
    ID:    uuid.New(),
    Email: "admin@dev.local",
    Name:  "Admin User",
    Role:  "admin",
  }

  if err := db.Create(&adminUser).Error; err != nil {
    return err
  }

  return nil
}