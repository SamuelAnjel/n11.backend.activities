package services

import (
	"activities/models"
	"activities/repositories"
	criteria "github.com/turispro/go_criteria"
	"github.com/xuri/excelize/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"strconv"
	"time"
)

type TicketSaleService struct {
	repo    *repositories.TicketSaleRepository
	counter *CounterService
}

func (s TicketSaleService) Create(ticket models.Ticket) (models.Ticket, error) {
	ticket.Id = primitive.NewObjectID()
	ticket.CreatedAt = time.Now()
	ticket.UpdatedAt = time.Now()
	count, err := s.counter.GetNextValue(ticket.ActivityId.String())
	if err != nil {
		return models.Ticket{}, err
	}
	ticket.Number = count
	if ticket.Payed {
		ticket.PaymentDate = time.Now()
	}
	return s.repo.Save(ticket)
}

func (s TicketSaleService) FindAll(id string, filter *criteria.Criteria) (*[]models.Ticket, error) {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	filter.Filters = append(filter.Filters, criteria.Filter{
		Field:    "activityId",
		Operator: "eq",
		Value:    hexId,
	})
	return s.repo.FindAll(filter)
}

func (s TicketSaleService) Update(id string, ticket models.Ticket) error {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	ticket.Id = hexId
	ticket.UpdatedAt = time.Now()
	if ticket.Payed && ticket.PaymentDate.Year() == 1 {
		ticket.PaymentDate = time.Now()
	}
	return s.repo.Update(ticket)
}

func (s TicketSaleService) Delete(id string) error {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(hexId)
}

func (s TicketSaleService) GenerateExcel(id string, extended string) (*excelize.File, error) {
	hexId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	filter := criteria.Filter{
		Field:    "activityId",
		Operator: "eq",
		Value:    hexId,
	}
	c := criteria.Criteria{
		Filters: []criteria.Filter{filter},
	}
	res, err := s.repo.FindAll(&c)
	if err != nil {
		return nil, err
	}
	var file *excelize.File
	if extended == "true" {
		file = generateExtendedExcel(res)
	} else {
		file = generateExcel(res)
	}
	return file, nil
}

func generateExtendedExcel(res *[]models.Ticket) *excelize.File {
	f := excelize.NewFile()
	sheet := "sheet1"
	f.NewSheet(sheet)
	f.SetCellValue(sheet, "A1", "Folio")
	f.SetCellValue(sheet, "B1", "Nombre")
	f.SetCellValue(sheet, "C1", "Logia")
	f.SetCellValue(sheet, "D1", "Fecha")
	f.SetCellValue(sheet, "E1", "Ítem")
	f.SetCellValue(sheet, "F1", "Cantidad")
	f.SetCellValue(sheet, "G1", "Pagado")
	f.SetCellValue(sheet, "H1", "Fecha Pago")
	f.SetCellValue(sheet, "I1", "Entregado")
	f.SetCellValue(sheet, "J1", "U.Actualización")
	f.SetCellValue(sheet, "K1", "M.Pago")

	for _, t := range *res {
		if t.Deleted {
			continue
		}
		for j, item := range t.Description {
			rowIndex := j + 2
			f.SetCellValue(sheet, "A"+strconv.Itoa(rowIndex), t.Number)
			f.SetCellValue(sheet, "B"+strconv.Itoa(rowIndex), t.Name)
			f.SetCellValue(sheet, "C"+strconv.Itoa(rowIndex), t.Lodge)
			f.SetCellValue(sheet, "D"+strconv.Itoa(rowIndex), t.CreatedAt)
			f.SetCellValue(sheet, "E"+strconv.Itoa(rowIndex), item.Item.Name)
			f.SetCellValue(sheet, "F"+strconv.Itoa(rowIndex), item.Qty)
			f.SetCellValue(sheet, "G"+strconv.Itoa(rowIndex), t.Payed)
			f.SetCellValue(sheet, "H"+strconv.Itoa(rowIndex), t.PaymentDate)
			f.SetCellValue(sheet, "I"+strconv.Itoa(rowIndex), t.Closed)
			f.SetCellValue(sheet, "J"+strconv.Itoa(rowIndex), t.UpdatedAt)
			f.SetCellValue(sheet, "K"+strconv.Itoa(rowIndex), t.PaymentMethods)
		}
	}
	return f
}

func generateExcel(res *[]models.Ticket) *excelize.File {
	f := excelize.NewFile()
	sheet := "Sheets1"
	f.NewSheet(sheet)
	f.SetCellValue(sheet, "A1", "Folio")
	f.SetCellValue(sheet, "B1", "Nombre")
	f.SetCellValue(sheet, "C1", "Logia")
	f.SetCellValue(sheet, "D1", "Fecha")
	f.SetCellValue(sheet, "E1", "Pagado")
	f.SetCellValue(sheet, "F1", "Fecha Pago")
	f.SetCellValue(sheet, "G1", "Entregado")
	f.SetCellValue(sheet, "H1", "U.Actualización")
	f.SetCellValue(sheet, "I1", "Total")
	f.SetCellValue(sheet, "J1", "M.Pago")

	for i, t := range *res {
		if t.Deleted {
			continue
		}
		rowIndex := i + 2
		f.SetCellValue(sheet, "A"+strconv.Itoa(rowIndex), t.Number)
		f.SetCellValue(sheet, "B"+strconv.Itoa(rowIndex), t.Name)
		f.SetCellValue(sheet, "C"+strconv.Itoa(rowIndex), t.Lodge)
		f.SetCellValue(sheet, "D"+strconv.Itoa(rowIndex), t.CreatedAt)
		f.SetCellValue(sheet, "E"+strconv.Itoa(rowIndex), t.Payed)
		f.SetCellValue(sheet, "F"+strconv.Itoa(rowIndex), t.PaymentDate)
		f.SetCellValue(sheet, "G"+strconv.Itoa(rowIndex), t.Closed)
		f.SetCellValue(sheet, "H"+strconv.Itoa(rowIndex), t.UpdatedAt)
		f.SetCellValue(sheet, "I"+strconv.Itoa(rowIndex), t.Total)
		f.SetCellValue(sheet, "J"+strconv.Itoa(rowIndex), t.PaymentMethods)
	}
	return f
}

func NewTicketSaleService(repo *repositories.TicketSaleRepository, counterService *CounterService) *TicketSaleService {
	return &TicketSaleService{repo, counterService}
}
