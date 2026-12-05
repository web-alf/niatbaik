package repository

import (
	"github.com/anrdart/niatbaik-api/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DonationRepo struct {
	db *gorm.DB
}

func NewDonationRepo(db *gorm.DB) *DonationRepo {
	return &DonationRepo{db: db}
}

func (r *DonationRepo) Create(donation *model.Donation) error {
	return r.db.Create(donation).Error
}

func (r *DonationRepo) FindByCampaign(campaignID uuid.UUID, limit int) ([]model.Donation, error) {
	var donations []model.Donation
	if err := r.db.Preload("Invoice").
		Joins("JOIN invoices ON invoices.id = donations.invoice_id").
		Where("donations.campaign_id = ? AND invoices.is_paid = ?", campaignID, true).
		Order(publicDonorOrder).Limit(limit).
		Find(&donations).Error; err != nil {
		return nil, err
	}
	return donations, nil
}

func (r *DonationRepo) FindByInvoice(invoiceID uuid.UUID) ([]model.Donation, error) {
	var donations []model.Donation
	if err := r.db.Where("invoice_id = ?", invoiceID).Find(&donations).Error; err != nil {
		return nil, err
	}
	return donations, nil
}

// FindByCampaignPage returns one page of a campaign's paid donations (newest first)
// plus the total count of paid donations, for the public "Load more" donor/doa list.
func (r *DonationRepo) FindByCampaignPage(campaignID uuid.UUID, limit, offset int) ([]model.Donation, int64, error) {
	base := r.db.Model(&model.Donation{}).
		Joins("JOIN invoices ON invoices.id = donations.invoice_id").
		Where("donations.campaign_id = ? AND invoices.is_paid = ?", campaignID, true)

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var donations []model.Donation
	if err := base.Preload("Invoice").
		Order(publicDonorOrder).
		Limit(limit).Offset(offset).
		Find(&donations).Error; err != nil {
		return nil, 0, err
	}
	return donations, total, nil
}

// publicDonorOrder is the ONE ordering for the public donor/doa list: donors who left a
// visible prayer come first (anonymous donors count as having none, since their doa is
// never shown), then newest first. Shared by the detail embed and the paged endpoint so
// "Load more" continues exactly where the first page ended.
const publicDonorOrder = "CASE WHEN invoices.is_anonymous = false AND COALESCE(TRIM(invoices.message), '') <> '' THEN 0 ELSE 1 END, donations.created_at desc, donations.id desc"
