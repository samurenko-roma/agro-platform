package auth

import (
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
)

// CommandRoles — матрица «команда → допустимые роли в организации».
// Имена команд — как в modules/*.go (RegisterCommands).
// Если команды нет в map — действует defaultRoles (owner, admin).
var (
	owner   = organization.OrgRoleOwner
	admin   = organization.OrgRoleAdmin
	agronom = organization.OrgRoleAgronom
	worker  = organization.OrgRoleWorker
	viewer  = organization.OrgRoleViewer
)

var CommandRoles = map[string][]organization.OrganizationRole{
	// ==== account ====
	"account.organization.create": {organization.OrgRoleOwner},
	"account.organization.switch": {
		organization.OrgRoleOwner, organization.OrgRoleAdmin,
		organization.OrgRoleAgronom, organization.OrgRoleWorker, organization.OrgRoleViewer,
	},

	// ==== catalog ====
	"catalog.cultivated.create_item":         {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"catalog.cultivated.update_item_profile": {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"catalog.cultivated.archive_item":        {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"catalog.cultivated.create_variant":      {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"catalog.cultivated.archive_variant":     {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},

	"catalog.material.create":  {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"catalog.material.update":  {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"catalog.material.archive": {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},

	"catalog.asset.create":  {organization.OrgRoleOwner, organization.OrgRoleAdmin},
	"catalog.asset.update":  {organization.OrgRoleOwner, organization.OrgRoleAdmin},
	"catalog.asset.archive": {organization.OrgRoleOwner, organization.OrgRoleAdmin},

	// ==== spatial ====
	"spatial.pu.create":  {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"spatial.pu.update":  {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"spatial.pu.archive": {organization.OrgRoleOwner, organization.OrgRoleAdmin},

	// ==== cultivation: growing_plan ====
	"cultivation.gp.create":       {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"cultivation.gp.update":       {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"cultivation.gp.archive":      {organization.OrgRoleOwner, organization.OrgRoleAdmin},
	"cultivation.gp.add_stage":    {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"cultivation.gp.update_stage": {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"cultivation.gp.remove_stage": {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},

	// ==== cultivation: batch ====
	"cultivation.batch.create":           {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"cultivation.batch.start":            {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker},
	"cultivation.batch.set_fruiting":     {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"cultivation.batch.start_harvesting": {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker},
	"cultivation.batch.complete":         {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker},
	"cultivation.batch.fail":             {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"cultivation.batch.archive":          {organization.OrgRoleOwner, organization.OrgRoleAdmin},
	"cultivation.batch.harvest":          {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker},

	// ==== inventory ====
	"inventory.stock.create":    {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"inventory.stock.add":       {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker},
	"inventory.stock.write_off": {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker},
	"inventory.stock.adjust":    {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"inventory.stock.archive":   {organization.OrgRoleOwner, organization.OrgRoleAdmin},

	// operations
	"operations.task.create":   {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"operations.task.assign":   {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"operations.task.start":    {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker},
	"operations.task.complete": {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker},
	"operations.task.cancel":   {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom},
	"operations.task.list":     {organization.OrgRoleOwner, organization.OrgRoleAdmin, organization.OrgRoleAgronom, organization.OrgRoleWorker, organization.OrgRoleViewer},
}

// defaultRoles — безопасный дефолт для команд, которых нет в матрице.
// Owner/admin — потому что они «управляют», а не «работают в поле».
var defaultRoles = []organization.OrganizationRole{
	organization.OrgRoleOwner,
	organization.OrgRoleAdmin,
}

// AllowedRoles возвращает роли, которым разрешена команда.
func AllowedRoles(command string) []organization.OrganizationRole {
	if roles, ok := CommandRoles[command]; ok {
		return roles
	}
	return defaultRoles
}
