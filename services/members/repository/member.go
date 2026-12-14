package repository

import (
	"gorm.io/gorm"

	"library/members/model"
)

type MemberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) *MemberRepository {
	return &MemberRepository{db: db}
}

func (r *MemberRepository) Create(member *model.Member, tx ...*gorm.DB) error {
	return conn(r.db, tx).Create(member).Error
}

func (r *MemberRepository) FindByID(id int64, tx ...*gorm.DB) (*model.Member, error) {
	var member model.Member

	return &member, conn(r.db, tx).First(&member, id).Error
}

func (r *MemberRepository) FindByEmail(email string, tx ...*gorm.DB) (*model.Member, error) {
	var member model.Member

	return &member, conn(r.db, tx).Where("email = ?", email).First(&member).Error
}

func (r *MemberRepository) CountByRole(role string, tx ...*gorm.DB) (int64, error) {
	var n int64

	return n, conn(r.db, tx).Model(&model.Member{}).Where("role = ?", role).Count(&n).Error
}

func (r *MemberRepository) List(query, status string, tx ...*gorm.DB) ([]model.Member, error) {
	db := conn(r.db, tx).Order("id")
	if query != "" {
		like := "%" + query + "%"
		db = db.Where("name LIKE ? OR email LIKE ?", like, like)
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}
	var members []model.Member

	return members, db.Find(&members).Error
}

func (r *MemberRepository) Update(member *model.Member, tx ...*gorm.DB) error {
	return conn(r.db, tx).Save(member).Error
}

func (r *MemberRepository) Delete(id int64, tx ...*gorm.DB) error {
	res := conn(r.db, tx).Delete(&model.Member{}, id)
	if res.Error == nil && res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return res.Error
}

func (r *MemberRepository) DeleteByStatus(status string, tx ...*gorm.DB) error {
	return conn(r.db, tx).Where("status = ?", status).Delete(&model.Member{}).Error
}

func conn(db *gorm.DB, tx []*gorm.DB) *gorm.DB {
	if len(tx) > 0 && tx[0] != nil {
		return tx[0]
	}

	return db
}
