package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type OrganizationRepository struct {
	tx uow.DB
}

func NewOrganizationRepository(db uow.DB) *OrganizationRepository {
	return &OrganizationRepository{tx: db}
}

// Save сохраняет организацию (с location/location_id).
func (r *OrganizationRepository) Save(ctx context.Context, org *organization.Organization) error {
	var locationArg any
	if org.Location != nil && !org.Location.IsZero() {
		geoJSON, err := json.Marshal(org.Location)
		if err != nil {
			return fmt.Errorf("marshal location: %w", err)
		}
		locationArg = string(geoJSON)
	}

	query := `
        INSERT INTO iam.organizations (
            id, name, tax_id, address, phone, email, is_active,
            location, location_id,
            created_at, updated_at
        ) VALUES (
            $1, $2, $3, $4, $5, $6, $7,
            ST_GeomFromGeoJSON($8), $9,
            $10, $11
        )
    `

	_, err := r.tx.Exec(ctx, query,
		org.ID,
		org.Name,
		org.TaxID,
		org.Address,
		org.Phone,
		org.Email,
		org.IsActive,
		locationArg, // $8: NULL или GeoJSON
		org.LocationID,
		org.CreatedAt,
		org.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save organization: %w", err)
	}
	return nil
}

// Update обновляет организацию.
func (r *OrganizationRepository) Update(ctx context.Context, org *organization.Organization) error {
	var locationArg any
	if org.Location != nil && !org.Location.IsZero() {
		geoJSON, err := json.Marshal(org.Location)
		if err != nil {
			return fmt.Errorf("marshal location: %w", err)
		}
		locationArg = string(geoJSON)
	}

	query := `
        UPDATE iam.organizations SET
            name        = $2,
            tax_id      = $3,
            address     = $4,
            phone       = $5,
            email       = $6,
            is_active   = $7,
            location    = ST_GeomFromGeoJSON($8),
            location_id = $9,
            updated_at  = $10
        WHERE id = $1
    `

	result, err := r.tx.Exec(ctx, query,
		org.ID,
		org.Name,
		org.TaxID,
		org.Address,
		org.Phone,
		org.Email,
		org.IsActive,
		locationArg, // $8
		org.LocationID,
		org.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update organization: %w", err)
	}
	if result.RowsAffected() == 0 {
		return organization.ErrOrganizationNotFound
	}
	return nil
}

// FindByID находит организацию по ID (с location).
func (r *OrganizationRepository) FindByID(ctx context.Context, id string) (*organization.Organization, error) {
	query := `
        SELECT id, name, tax_id, address, phone, email, is_active,
               ST_AsGeoJSON(location) AS location_geojson, location_id,
               created_at, updated_at
        FROM iam.organizations
        WHERE id = $1
    `
	row := r.tx.QueryRow(ctx, query, id)
	return scanOrganization(row)
}

// FindByName находит организацию по названию.
func (r *OrganizationRepository) FindByName(ctx context.Context, name string) (*organization.Organization, error) {
	query := `
        SELECT id, name, tax_id, address, phone, email, is_active,
               ST_AsGeoJSON(location) AS location_geojson, location_id,
               created_at, updated_at
        FROM iam.organizations
        WHERE name = $1
    `
	row := r.tx.QueryRow(ctx, query, name)
	return scanOrganization(row)
}

// FindByTaxID находит организацию по ИНН.
func (r *OrganizationRepository) FindByTaxID(ctx context.Context, taxID string) (*organization.Organization, error) {
	if taxID == "" {
		return nil, organization.ErrOrganizationNotFound
	}
	query := `
        SELECT id, name, tax_id, address, phone, email, is_active,
               ST_AsGeoJSON(location) AS location_geojson, location_id,
               created_at, updated_at
        FROM iam.organizations
        WHERE tax_id = $1
    `
	row := r.tx.QueryRow(ctx, query, taxID)
	return scanOrganization(row)
}

// Delete удаляет организацию.
func (r *OrganizationRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM iam.organizations WHERE id = $1`
	result, err := r.tx.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete organization: %w", err)
	}
	if result.RowsAffected() == 0 {
		return organization.ErrOrganizationNotFound
	}
	return nil
}

// List — список организаций с фильтрацией.
func (r *OrganizationRepository) List(ctx context.Context, filter repository.OrganizationFilter) ([]*organization.Organization, int, error) {
	baseQuery := ` FROM iam.organizations o WHERE 1=1 `
	var args []any
	idx := 1

	if filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (o.name ILIKE $%d OR o.tax_id ILIKE $%d)", idx, idx)
		args = append(args, "%"+filter.Search+"%")
		idx++
	}
	if filter.IsActive != nil {
		baseQuery += fmt.Sprintf(" AND o.is_active = $%d", idx)
		args = append(args, *filter.IsActive)
		idx++
	}

	countQuery := `SELECT COUNT(*) ` + baseQuery
	var total int
	if err := r.tx.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count organizations: %w", err)
	}

	dataQuery := `
        SELECT o.id, o.name, o.tax_id, o.address, o.phone, o.email, o.is_active,
               ST_AsGeoJSON(o.location) AS location_geojson, o.location_id,
               o.created_at, o.updated_at
    ` + baseQuery + ` ORDER BY o.created_at DESC `

	if filter.Limit > 0 {
		dataQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", idx, idx+1)
		args = append(args, filter.Limit, filter.Offset)
		idx += 2
		_ = idx
	}

	rows, err := r.tx.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list organizations: %w", err)
	}
	defer rows.Close()

	var orgs []*organization.Organization
	for rows.Next() {
		org, err := scanOrganization(rows)
		if err != nil {
			return nil, 0, err
		}
		orgs = append(orgs, org)
	}
	return orgs, total, rows.Err()
}

// ListByUser — организации пользователя.
func (r *OrganizationRepository) ListByUser(ctx context.Context, userID string) ([]*organization.Organization, error) {
	query := `
        SELECT o.id, o.name, o.tax_id, o.address, o.phone, o.email, o.is_active,
               ST_AsGeoJSON(o.location) AS location_geojson, o.location_id,
               o.created_at, o.updated_at
        FROM iam.organizations o
        INNER JOIN iam.memberships m ON m.organization_id = o.id
        WHERE m.user_id = $1 AND m.is_active = true AND o.is_active = true
        ORDER BY o.created_at DESC
    `
	rows, err := r.tx.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list organizations by user: %w", err)
	}
	defer rows.Close()

	var orgs []*organization.Organization
	for rows.Next() {
		org, err := scanOrganization(rows)
		if err != nil {
			return nil, err
		}
		orgs = append(orgs, org)
	}
	return orgs, rows.Err()
}

func (r *OrganizationRepository) Activate(ctx context.Context, id string) error {
	query := `UPDATE iam.organizations SET is_active = true, updated_at = NOW() WHERE id = $1`
	_, err := r.tx.Exec(ctx, query, id)
	return err
}

func (r *OrganizationRepository) Deactivate(ctx context.Context, id string) error {
	query := `UPDATE iam.organizations SET is_active = false, updated_at = NOW() WHERE id = $1`
	_, err := r.tx.Exec(ctx, query, id)
	return err
}

// ---------- helpers ----------

func scanOrganization(row interface{ Scan(...any) error }) (*organization.Organization, error) {
	var (
		org          organization.Organization
		locationJSON sql.NullString
		locationID   sql.NullString
	)
	if err := row.Scan(
		&org.ID, &org.Name, &org.TaxID, &org.Address, &org.Phone, &org.Email, &org.IsActive,
		&locationJSON, &locationID,
		&org.CreatedAt, &org.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, organization.ErrOrganizationNotFound
		}
		return nil, fmt.Errorf("failed to scan organization: %w", err)
	}
	if locationJSON.Valid {
		geom, err := vo.GeometryFromJSON([]byte(locationJSON.String))
		if err != nil {
			return nil, fmt.Errorf("parse location: %w", err)
		}
		org.Location = &geom
	}
	if locationID.Valid {
		id := vo.ID(locationID.String)
		org.LocationID = &id
	}
	return &org, nil
}
