package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/roles/service"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/middlewares"
)

type RoleController struct {
	roleService       service.RoleService
	permissionService service.PermissionService
}

func NewRoleController(roleService service.RoleService, permissionService service.PermissionService) *RoleController {
	return &RoleController{
		roleService:       roleService,
		permissionService: permissionService,
	}
}

func (ctrl *RoleController) Route(router fiber.Router) {
	roles := router.Group("/roles", middlewares.JWTAuthMiddleware())

	roles.Get("/", ctrl.ListRoles)
	roles.Post("/", ctrl.CreateRole)
	roles.Get("/:id", ctrl.GetRole)
	roles.Put("/:id", ctrl.UpdateRole)
	roles.Delete("/:id", ctrl.DeleteRole)
	roles.Post("/:id/permissions", ctrl.AssignPermissions)

	// Permissions endpoints
	permissions := router.Group("/permissions", middlewares.JWTAuthMiddleware())
	permissions.Get("/", ctrl.ListPermissions)
}

func (ctrl *RoleController) CreateRole(c *fiber.Ctx) error {
	var req dto.CreateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.roleService.Create(&req)
	if err != nil {
		log.Error(err, "Failed to create role")
		return middlewares.ErrorHandler(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}

func (ctrl *RoleController) GetRole(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.roleService.GetByID(id)
	if err != nil {
		log.Error(err, "Failed to get role")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

func (ctrl *RoleController) ListRoles(c *fiber.Ctx) error {
	var query dto.ListRolesQuery
	if err := c.QueryParser(&query); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.roleService.List(&query)
	if err != nil {
		log.Error(err, "Failed to list roles")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

func (ctrl *RoleController) UpdateRole(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	var req dto.UpdateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.roleService.Update(id, &req)
	if err != nil {
		log.Error(err, "Failed to update role")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

func (ctrl *RoleController) DeleteRole(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	if err := ctrl.roleService.Delete(id); err != nil {
		log.Error(err, "Failed to delete role")
		return middlewares.ErrorHandler(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (ctrl *RoleController) AssignPermissions(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	var req dto.AssignPermissionsRequest
	if err := c.BodyParser(&req); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.roleService.AssignPermissions(id, &req)
	if err != nil {
		log.Error(err, "Failed to assign permissions")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(fiber.Map{
		"role_id":     result.ID,
		"permissions": result.Permissions,
	})
}

func (ctrl *RoleController) ListPermissions(c *fiber.Ctx) error {
	var query dto.ListPermissionsQuery
	if err := c.QueryParser(&query); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.permissionService.List(&query)
	if err != nil {
		log.Error(err, "Failed to list permissions")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}
