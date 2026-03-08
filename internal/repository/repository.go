package repository

import (
	"context"
	"errors"

	"github.com/kkazantsevrv/department-api/internal/model"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateDepartment(ctx context.Context, dept *model.Department) error {
	return r.db.WithContext(ctx).Create(dept).Error
}

func (r *Repository) GetDepartmentByID(ctx context.Context, id int) (*model.Department, error) {
	var dept model.Department
	err := r.db.WithContext(ctx).First(&dept, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &dept, err
}

func (r *Repository) CreateEmployee(ctx context.Context, emp *model.Employee) error {
	return r.db.WithContext(ctx).Create(emp).Error
}

func (r *Repository) GetSubTree(ctx context.Context, rootID, maxDepth int) ([]model.Department, error) {
	var depts []model.Department
	query := `
		WITH RECURSIVE tree AS (
			SELECT id, name, parent_id, created_at, 1 as depth
			FROM departments WHERE id = ?
			UNION ALL
			SELECT d.id, d.name, d.parent_id, d.created_at, t.depth + 1
			FROM departments d
			INNER JOIN tree t ON d.parent_id = t.id
			WHERE t.depth < ?
		)
		SELECT id, name, parent_id, created_at FROM tree ORDER BY depth, id;
	`
	err := r.db.WithContext(ctx).Raw(query, rootID, maxDepth).Scan(&depts).Error
	return depts, err
}

func (r *Repository) GetEmployeesByDeptIDs(ctx context.Context, deptIDs []int) ([]model.Employee, error) {
	var emps []model.Employee
	err := r.db.WithContext(ctx).Where("department_id IN ?", deptIDs).Order("created_at ASC").Find(&emps).Error
	return emps, err
}

func (r *Repository) UpdateDepartment(ctx context.Context, dept *model.Department) error {
	return r.db.WithContext(ctx).Save(dept).Error
}

func (r *Repository) CheckCycle(ctx context.Context, departmentID, newParentID int) (bool, error) {
	var hasCycle bool
	query := `
		WITH RECURSIVE tree AS (
			SELECT id, parent_id FROM departments WHERE id = ?
			UNION
			SELECT d.id, d.parent_id FROM departments d
			INNER JOIN tree t ON t.parent_id = d.id
		)
		SELECT EXISTS(SELECT 1 FROM tree WHERE id = ?);
	`
	err := r.db.WithContext(ctx).Raw(query, newParentID, departmentID).Scan(&hasCycle).Error
	return hasCycle, err
}

func (r *Repository) DeleteDepartmentCascade(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&model.Department{}, id).Error
}

func (r *Repository) DeleteDepartmentReassign(ctx context.Context, id, targetDeptID int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Employee{}).Where("department_id = ?", id).Update("department_id", targetDeptID).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Department{}, id).Error
	})
}
