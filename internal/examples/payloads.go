package examples

import (
	"fmt"
	"go-reports/internal/layout/tree"
	"go-reports/internal/report"
)

func BuildPayload(reportType, format string) (report.RenderPayload, error) {
	switch reportType {
	case "project_registry":
		return projectRegistry(format), nil
	case "income_and_expenses":
		return incomeAndExpenses(format), nil
	case "tasks_and_problems":
		return tasksAndProblems(format), nil
	case "tasks_tree_body":
		return tasksTreeBody(format), nil
	case "employees":
		return employees(format), nil
	default:
		return report.RenderPayload{}, fmt.Errorf("unknown report type: %s", reportType)
	}
}

func projectRegistry(format string) report.RenderPayload {
	return report.RenderPayload{
		ReportType: "project_registry",
		Format:     format,
		Title:      "Реестр проектов",
		HeaderData: map[string]string{
			"project_name":   "Название проекта",
			"project_status": "Статус",
			"project_budget": "Бюджет",
		},
		Structure: map[string]report.StructureItem{
			"project_name":   {},
			"project_status": {},
			"project_budget": {},
		},
		Rows: []tree.BodyTree{
			{Nodes: []*tree.BodyNode{{FieldName: "project_name", Item: "Сигнализация"}, {FieldName: "project_status", Item: "В работе"}, {FieldName: "project_budget", Item: "850000"}}},
			{Nodes: []*tree.BodyNode{{FieldName: "project_name", Item: "Мост 41км"}, {FieldName: "project_status", Item: "План"}, {FieldName: "project_budget", Item: "1200000"}}},
		},
	}
}

func incomeAndExpenses(format string) report.RenderPayload {
	return report.RenderPayload{
		ReportType: "income_and_expenses",
		Format:     format,
		Title:      "Доходы и расходы",
		HeaderData: map[string]string{
			"project_name":     "Проект",
			"planned_incomes":  "Доходы план",
			"actual_incomes":   "Доходы факт",
			"planned_expenses": "Расходы план",
			"actual_expenses":  "Расходы факт",
			"planned_profit":   "Прибыль план",
			"actual_profit":    "Прибыль факт",
		},
		Structure: map[string]report.StructureItem{
			"project_name":     {},
			"planned_incomes":  {},
			"actual_incomes":   {},
			"planned_expenses": {},
			"actual_expenses":  {},
			"planned_profit":   {},
			"actual_profit":    {},
		},
		Rows: []tree.BodyTree{
			{Nodes: []*tree.BodyNode{
				{FieldName: "project_name", Item: "Депо Север"},
				{FieldName: "planned_incomes", Item: "1500000"},
				{FieldName: "actual_incomes", Item: "1450000"},
				{FieldName: "planned_expenses", Item: "900000"},
				{FieldName: "actual_expenses", Item: "940000"},
				{FieldName: "planned_profit", Item: "600000"},
				{FieldName: "actual_profit", Item: "510000"},
			}},
		},
	}
}

func tasksAndProblems(format string) report.RenderPayload {
	return report.RenderPayload{
		ReportType: "tasks_and_problems",
		Format:     format,
		Title:      "Задачи и проблемы",
		HeaderData: map[string]string{
			"project_name": "Проект",
			"task_name":    "Задача",
			"task_status":  "Статус задачи",
		},
		Structure: map[string]report.StructureItem{
			"project_name": {},
			"task_name":    {},
			"task_status":  {},
		},
		Rows: []tree.BodyTree{
			{Nodes: []*tree.BodyNode{
				{FieldName: "project_name", Item: "Система оплаты"},
				{FieldName: "task_name", Item: "Интеграция API"},
				{FieldName: "task_status", Item: "Просрочена"},
			}},
			{Nodes: []*tree.BodyNode{
				{FieldName: "project_name", Item: "Система оплаты"},
				{FieldName: "task_name", Item: "Нагрузочное тестирование"},
				{FieldName: "task_status", Item: "В работе"},
			}},
		},
	}
}

func employees(format string) report.RenderPayload {
	parent := "Общее кол-во задач исполнителя"
	return report.RenderPayload{
		ReportType: "employees",
		Format:     format,
		Title:      "Отчет по сотрудникам",
		HeaderData: map[string]string{
			"employee_full_name":                      "ФИО",
			"project_name":                            "Проект",
			"project_executor_task_count":             "Всего",
			"project_executor_completed_task_count":   "Завершено",
			"project_executor_in_progress_task_count": "В работе",
		},
		Structure: map[string]report.StructureItem{
			"employee_full_name":                      {},
			"project_name":                            {},
			parent:                                    {},
			"project_executor_task_count":             {ParentFieldName: &parent},
			"project_executor_completed_task_count":   {ParentFieldName: &parent},
			"project_executor_in_progress_task_count": {ParentFieldName: &parent},
		},
		Rows: []tree.BodyTree{
			{Nodes: []*tree.BodyNode{
				{FieldName: "employee_full_name", Item: "Иванов И.И."},
				{FieldName: "project_name", Item: "ЭДО"},
				{FieldName: "project_executor_task_count", Item: "12"},
				{FieldName: "project_executor_completed_task_count", Item: "7"},
				{FieldName: "project_executor_in_progress_task_count", Item: "5"},
			}},
		},
	}
}

func tasksTreeBody(format string) report.RenderPayload {
	return report.RenderPayload{
		ReportType: "tasks_tree_body",
		Format:     format,
		Title:      "Древовидные задачи в теле отчета",
		HeaderData: map[string]string{
			"project_name":  "Проект",
			"task_name":     "Задача",
			"task_status":   "Статус",
			"task_executor": "Исполнитель",
		},
		Structure: map[string]report.StructureItem{
			"project_name":  {},
			"task_name":     {},
			"task_status":   {},
			"task_executor": {},
		},
		Rows: []tree.BodyTree{
			{
				Nodes: []*tree.BodyNode{
					{
						FieldName: "project_name",
						Item:      "Система оплаты",
						Children: []*tree.BodyNode{
							{
								FieldName: "task_name",
								Item:      "Интеграция API",
								Children: []*tree.BodyNode{
									{FieldName: "task_status", Item: "В работе"},
									{FieldName: "task_executor", Item: "Иванов"},
								},
							},
							{
								FieldName: "task_name",
								Item:      "Нагрузочное тестирование",
								Children: []*tree.BodyNode{
									{FieldName: "task_status", Item: "План"},
									{FieldName: "task_executor", Item: "Петров"},
								},
							},
						},
					},
				},
			},
			{
				Nodes: []*tree.BodyNode{
					{
						FieldName: "project_name",
						Item:      "Электронный документооборот",
						Children: []*tree.BodyNode{
							{
								FieldName: "task_name",
								Item:      "Согласование шаблонов",
								Children: []*tree.BodyNode{
									{FieldName: "task_status", Item: "Просрочена"},
									{FieldName: "task_executor", Item: "Сидоров"},
								},
							},
							{
								FieldName: "task_name",
								Item:      "Переход на prod",
								Children: []*tree.BodyNode{
									{FieldName: "task_status", Item: "План"},
									{FieldName: "task_executor", Item: "Козлова"},
								},
							},
							{
								FieldName: "task_name",
								Item:      "Обучение пользователей",
								Children: []*tree.BodyNode{
									{FieldName: "task_status", Item: "Не начато"},
									{FieldName: "task_executor", Item: "Орлов"},
								},
							},
						},
					},
				},
			},
		},
	}
}
