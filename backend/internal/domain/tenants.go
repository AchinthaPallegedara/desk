package domain

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/claviq/desk/backend/assets"
	"github.com/claviq/desk/backend/internal/models"
)

type NewTenant struct {
	BusinessName string
	OwnerEmail   string
	PasswordHash string
}

// BootstrapTenant creates a tenant with its owner user, number sequences,
// default VAT rate and default templates. It must be given the schema-owner
// connection: the app role cannot create tenants.
func BootstrapTenant(ctx context.Context, ownerDB *gorm.DB, in NewTenant) (*models.Tenant, *models.User, error) {
	name := strings.TrimSpace(in.BusinessName)
	email := strings.ToLower(strings.TrimSpace(in.OwnerEmail))
	if name == "" || !strings.Contains(email, "@") || in.PasswordHash == "" {
		return nil, nil, invalid("business name, owner email and password are required")
	}
	var tenant models.Tenant
	var user models.User
	err := ownerDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		terms := "1. This document is valid for 30 days from the date of issue.\n2. Payments are due as per the schedule above.\n3. Prices are in LKR and include taxes where shown."
		tenant = models.Tenant{ID: uuid.Must(uuid.NewV7()), Name: name, Currency: "LKR", DefaultTerms: &terms,
			DefaultValidityDays: 30, DefaultPaymentDays: 14}
		if err := tx.Create(&tenant).Error; err != nil {
			return err
		}
		user = models.User{TenantID: tenant.ID, Email: email, PasswordHash: in.PasswordHash, Role: "owner"}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		for _, seq := range []models.NumberSequence{
			{TenantID: tenant.ID, DocType: "estimate", Prefix: "EST", Format: "{prefix}-{yyyy}-{seq:4}", ResetPolicy: "yearly", NextValue: 1},
			{TenantID: tenant.ID, DocType: "invoice", Prefix: "INV", Format: "{prefix}-{yyyy}-{seq:4}", ResetPolicy: "yearly", NextValue: 1},
		} {
			if err := tx.Create(&seq).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&models.TaxRate{TenantID: tenant.ID, Name: "VAT", Rate: decimal.NewFromInt(18), IsDefault: true, Active: true}).Error; err != nil {
			return err
		}
		for _, dt := range []string{KindEstimate, KindInvoice} {
			t := models.Template{TenantID: tenant.ID, Name: "Standard " + dt, DocType: dt, IsDefault: true}
			if err := tx.Create(&t).Error; err != nil {
				return err
			}
			tv := models.TemplateVersion{TenantID: tenant.ID, TemplateID: t.ID, DocType: dt, Version: 1,
				TypstSource: assets.DefaultTemplate(dt), CreatedVia: "system"}
			if err := tx.Create(&tv).Error; err != nil {
				return err
			}
			if err := tx.Model(&t).Update("current_version_id", tv.ID).Error; err != nil {
				return err
			}
		}
		return tx.Create(&models.AuditLog{TenantID: tenant.ID, UserID: &user.ID, Via: "system",
			Action: "create", Entity: "tenant", EntityID: ptr(tenant.ID.String())}).Error
	})
	return &tenant, &user, mapError(err)
}

func ptr[T any](v T) *T { return &v }

// UpgradeBuiltinTemplates moves every template that is still on an unmodified,
// older built-in source to the current built-in source, as a new version (the
// old one stays restorable). Customised templates are never touched. Needs the
// schema-owner connection: it spans all tenants. Returns how many were upgraded.
func UpgradeBuiltinTemplates(ctx context.Context, ownerDB *gorm.DB) (int, error) {
	upgraded := 0
	for _, docType := range []string{KindEstimate, KindInvoice} {
		src := assets.DefaultTemplate(docType)
		old := assets.PreviousDefaults[docType]
		if len(old) == 0 {
			continue
		}
		type row struct {
			ID       uuid.UUID
			TenantID uuid.UUID
			Version  int
		}
		var rows []row
		err := ownerDB.WithContext(ctx).Raw(`
			SELECT t.id, t.tenant_id, (SELECT max(version) FROM template_versions x WHERE x.template_id = t.id) AS version
			FROM templates t JOIN template_versions v ON v.id = t.current_version_id
			WHERE t.doc_type = ? AND encode(sha256(convert_to(v.typst_source, 'UTF8')), 'hex') IN ?`,
			docType, old).Scan(&rows).Error
		if err != nil {
			return upgraded, err
		}
		for _, r := range rows {
			err := ownerDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				tv := models.TemplateVersion{TenantID: r.TenantID, TemplateID: r.ID, DocType: docType,
					Version: r.Version + 1, TypstSource: src, CreatedVia: "system"}
				if err := tx.Create(&tv).Error; err != nil {
					return err
				}
				if err := tx.Model(&models.Template{}).Where("id = ?", r.ID).Update("current_version_id", tv.ID).Error; err != nil {
					return err
				}
				return tx.Create(&models.AuditLog{TenantID: r.TenantID, Via: "system", Action: "upgrade_builtin",
					Entity: "template", EntityID: ptr(r.ID.String()),
					Changes: ptr(models.NewJSONB[any](map[string]any{"version": tv.Version}))}).Error
			})
			if err != nil {
				return upgraded, err
			}
			upgraded++
		}
	}
	return upgraded, nil
}
