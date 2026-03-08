package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kkazantsevrv/department-api/internal/model"
	"github.com/kkazantsevrv/department-api/internal/repository"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation error")
	ErrConflict   = errors.New("conflict")
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateDepartment(ctx context.Context, name string, parentID *int) (*model.Department, error) {
	name = strings.TrimSpace(name)
	if len(name) < 1 || len(name) > 200 {
		return nil, ErrValidation // [cite: 16]
	}

	if parentID != nil {
		parent, err := s.repo.GetDepartmentByID(ctx, *parentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, ErrValidation // нет parentов
		}
	}

	dept := &model.Department{Name: name, ParentID: parentID}
	if err := s.repo.CreateDepartment(ctx, dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *Service) CreateEmployee(ctx context.Context, deptID int, fullName, position string, hiredAt *time.Time) (*model.Employee, error) {
	fullName, position = strings.TrimSpace(fullName), strings.TrimSpace(position)
	if len(fullName) < 1 || len(fullName) > 200 || len(position) < 1 || len(position) > 200 {
		return nil, ErrValidation // [cite: 19, 21]
	}

	dept, err := s.repo.GetDepartmentByID(ctx, deptID)
	if err != nil {
		return nil, err
	}
	if dept == nil {
		return nil, ErrNotFound //Нельзя создать сотрудника в несуществующем подразделении (404) [cite: 16]
	}

	emp := &model.Employee{DepartmentID: deptID, FullName: fullName, Position: position, HiredAt: hiredAt}
	if err := s.repo.CreateEmployee(ctx, emp); err != nil {
		return nil, err
	}
	return emp, nil
}

func (s *Service) GetDepartmentTree(ctx context.Context, id, depth int, includeEmployees bool) (*model.Department, error) {
	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	} // максимум 5 [cite: 7]

	depts, err := s.repo.GetSubTree(ctx, id, depth)
	if err != nil {
		return nil, err
	}
	if len(depts) == 0 {
		return nil, ErrNotFound
	}

	var emps []model.Employee
	if includeEmployees {
		var ids []int
		for _, d := range depts {
			ids = append(ids, d.ID)
		}
		emps, err = s.repo.GetEmployeesByDeptIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
	}

	return buildTree(depts, emps, id), nil
}

func buildTree(depts []model.Department, emps []model.Employee, rootID int) *model.Department {
	deptMap := make(map[int]*model.Department)
	for i := range depts {
		depts[i].Children = []model.Department{}
		depts[i].Employees = []model.Employee{}
		deptMap[depts[i].ID] = &depts[i]
	}

	for _, emp := range emps {
		if d, ok := deptMap[emp.DepartmentID]; ok {
			d.Employees = append(d.Employees, emp)
		}
	}

	var root *model.Department
	for _, dept := range deptMap {
		if dept.ID == rootID {
			root = dept
		} else if dept.ParentID != nil {
			if parent, ok := deptMap[*dept.ParentID]; ok {
				parent.Children = append(parent.Children, *dept)
			}
		}
	}
	return root
}

func (s *Service) UpdateDepartment(ctx context.Context, id int, newName *string, newParentID *int) (*model.Department, error) {
	dept, err := s.repo.GetDepartmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if dept == nil {
		return nil, ErrNotFound
	}

	if newName != nil {
		name := strings.TrimSpace(*newName)
		if len(name) < 1 || len(name) > 200 {
			return nil, ErrValidation // [cite: 16]
		}
		dept.Name = name
	}

	if newParentID != nil {
		if *newParentID == id {
			return nil, ErrConflict //Нельзя сделать подразделение родителем самого себя [cite: 22]
		}

		parent, err := s.repo.GetDepartmentByID(ctx, *newParentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, ErrValidation
		}

		// Проверка на циклы
		hasCycle, err := s.repo.CheckCycle(ctx, id, *newParentID)
		if err != nil {
			return nil, err
		}
		if hasCycle {
			return nil, ErrConflict
		}

		dept.ParentID = newParentID
	}

	if err := s.repo.UpdateDepartment(ctx, dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *Service) DeleteDepartment(ctx context.Context, id int, mode string, reassignTo *int) error {
	dept, err := s.repo.GetDepartmentByID(ctx, id)
	if err != nil {
		return err
	}
	if dept == nil {
		return ErrNotFound
	}

	if mode == "cascade" {
		return s.repo.DeleteDepartmentCascade(ctx, id) // [cite: 13]
	} else if mode == "reassign" {
		if reassignTo == nil {
			return ErrValidation
		} // [cite: 14]

		targetDept, err := s.repo.GetDepartmentByID(ctx, *reassignTo)
		if err != nil {
			return err
		}
		if targetDept == nil {
			return ErrValidation
		}

		return s.repo.DeleteDepartmentReassign(ctx, id, *reassignTo) // [cite: 13]
	}

	return ErrValidation
}
