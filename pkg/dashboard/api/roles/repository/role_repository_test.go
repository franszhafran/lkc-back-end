package repository

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/testutil"
)

func TestRoleRepository_Create(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewRoleRepository(db)

	role := testutil.NewTestRole()
	err := repo.Create(role)
	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, role.ID)

	// Verify it was created
	found, err := repo.GetByID(role.ID)
	assert.NoError(t, err)
	assert.Equal(t, role.Name, found.Name)
}

func TestRoleRepository_GetByID(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewRoleRepository(db)

	role := testutil.NewTestRole()
	err := repo.Create(role)
	require.NoError(t, err)

	found, err := repo.GetByID(role.ID)
	assert.NoError(t, err)
	assert.Equal(t, role.ID, found.ID)
	assert.Equal(t, role.Name, found.Name)
}

func TestRoleRepository_List(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewRoleRepository(db)

	// Create multiple roles
	for i := 0; i < 3; i++ {
		role := testutil.NewTestRole()
		err := repo.Create(role)
		require.NoError(t, err)
	}

	// List all
	roles, total, err := repo.List(1, 10)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, int(total), 3)
	assert.GreaterOrEqual(t, len(roles), 3)
}

func TestRoleRepository_Update(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewRoleRepository(db)

	role := testutil.NewTestRole()
	err := repo.Create(role)
	require.NoError(t, err)

	// Update
	role.Name = "updated_role"
	role.Description = "Updated Description"
	err = repo.Update(role)
	assert.NoError(t, err)

	// Verify update
	found, err := repo.GetByID(role.ID)
	assert.NoError(t, err)
	assert.Equal(t, "updated_role", found.Name)
	assert.Equal(t, "Updated Description", found.Description)
}

func TestRoleRepository_Delete(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewRoleRepository(db)

	role := testutil.NewTestRole()
	err := repo.Create(role)
	require.NoError(t, err)

	// Delete
	err = repo.Delete(role.ID)
	assert.NoError(t, err)

	// Verify deleted
	_, err = repo.GetByID(role.ID)
	assert.Error(t, err)
}

func TestRoleRepository_AssignPermissions(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewRoleRepository(db)

	role := testutil.NewTestRole()
	err := repo.Create(role)
	require.NoError(t, err)

	// Create permissions
	perm1 := testutil.NewTestPermission()
	perm2 := testutil.NewTestPermission()
	err = db.Create(perm1).Error
	require.NoError(t, err)
	err = db.Create(perm2).Error
	require.NoError(t, err)

	// Assign permissions
	err = repo.AssignPermissions(role.ID, []uuid.UUID{perm1.ID, perm2.ID})
	assert.NoError(t, err)

	// Verify assigned
	permissions, err := repo.GetPermissions(role.ID)
	assert.NoError(t, err)
	assert.Len(t, permissions, 2)
}

func TestRoleRepository_AssignPermissions_ReplacesExisting(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewRoleRepository(db)

	role := testutil.NewTestRole()
	err := repo.Create(role)
	require.NoError(t, err)

	// Create permissions
	perm1 := testutil.NewTestPermission()
	perm2 := testutil.NewTestPermission()
	perm3 := testutil.NewTestPermission()
	err = db.Create(perm1).Error
	require.NoError(t, err)
	err = db.Create(perm2).Error
	require.NoError(t, err)
	err = db.Create(perm3).Error
	require.NoError(t, err)

	// Assign first set
	err = repo.AssignPermissions(role.ID, []uuid.UUID{perm1.ID, perm2.ID})
	require.NoError(t, err)

	// Assign new set (should replace)
	err = repo.AssignPermissions(role.ID, []uuid.UUID{perm3.ID})
	assert.NoError(t, err)

	// Verify only perm3 is assigned
	permissions, err := repo.GetPermissions(role.ID)
	assert.NoError(t, err)
	assert.Len(t, permissions, 1)
	assert.Equal(t, perm3.ID, permissions[0].ID)
}

func TestRoleRepository_GetPermissions(t *testing.T) {
	db := testutil.SetupTestDB(t)
	repo := NewRoleRepository(db)

	role := testutil.NewTestRole()
	err := repo.Create(role)
	require.NoError(t, err)

	// Initially no permissions
	permissions, err := repo.GetPermissions(role.ID)
	assert.NoError(t, err)
	assert.Len(t, permissions, 0)

	// Assign some
	perm := testutil.NewTestPermission()
	err = db.Create(perm).Error
	require.NoError(t, err)

	err = repo.AssignPermissions(role.ID, []uuid.UUID{perm.ID})
	require.NoError(t, err)

	// Should have permissions now
	permissions, err = repo.GetPermissions(role.ID)
	assert.NoError(t, err)
	assert.Len(t, permissions, 1)
}
