package httpportal

import (
	"fmt"
	"html/template"
	"io/fs"
	"net/http"

	"buyer-portal/internal/application"
	"buyer-portal/internal/domain"

	"github.com/labstack/echo/v4"
)

type step struct{ Title, Detail, State string }

type page struct {
	Order                           domain.Order
	Stage                           int
	Title, Description, Next, Badge string
	Steps                           []step
	Items                           []domain.Item
	Count                           int
	Total                           int64
	Percent                         int
	InvoiceAvailable                bool
}

func present(v application.Overview) page {
	p := page{
		Order: v.Order, Stage: int(v.Stage), Items: v.Items,
		Count: v.Summary.Matched, Total: v.Summary.TotalKopecks,
		InvoiceAvailable: v.InvoiceAvailable,
	}
	if len(p.Items) > 0 {
		p.Percent = p.Count * 100 / len(p.Items)
	}
	p.Steps = []step{
		{Title: "Заявка получена", Detail: "Данные приняты"},
		{Title: "Подбор товаров", Detail: "Уточняем предложения"},
		{Title: "Предложение готово", Detail: "Можно изучить счёт"},
	}
	for i := range p.Steps {
		switch {
		case application.Stage(i) < v.Stage:
			p.Steps[i].State = "done"
		case application.Stage(i) == v.Stage:
			p.Steps[i].State = "current"
		default:
			p.Steps[i].State = "future"
		}
	}
	switch v.Stage {
	case application.Received:
		p.Title, p.Description, p.Next, p.Badge = "Заявка получена", "Мы получили список товаров и передали его специалисту.", "Ожидайте начала подбора. От вас ничего не требуется.", "Получена"
	case application.OfferReady:
		p.Title, p.Description, p.Next, p.Badge = "Предложение готово", "Предварительное предложение подготовлено по найденным товарам.", "Изучите счёт и уточните оставшуюся позицию у менеджера.", "Предложение готово"
	default:
		p.Title, p.Description, p.Next, p.Badge = "Подбираем товары", "Сверяем позиции заявки с предложениями поставщиков.", "От вас пока ничего не требуется. Мы продолжим подбор.", "В работе"
	}
	return p
}

func money(n int64) string {
	rubles := fmt.Sprint(n / 100)
	for i := len(rubles) - 3; i > 0; i -= 3 {
		rubles = rubles[:i] + " " + rubles[i:]
	}
	if n%100 != 0 {
		rubles += fmt.Sprintf(",%02d", n%100)
	}
	return rubles + " ₽"
}

// New wires HTTP routes to the application service and embedded web files.
func New(service *application.Service, files fs.FS) (*echo.Echo, error) {
	t, err := template.New("index.html").Funcs(template.FuncMap{
		"money":   money,
		"number":  func(i int) string { return fmt.Sprintf("%02d", i) },
		"ordinal": func(i int) int { return i + 1 },
	}).ParseFS(files, "index.html")
	if err != nil {
		return nil, err
	}
	e := echo.New()
	e.HideBanner = true
	e.GET("/", func(c echo.Context) error {
		v, err := service.Overview(application.ParseStage(c.QueryParam("stage")))
		if err != nil {
			return err
		}
		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return t.Execute(c.Response(), present(v))
	})
	e.GET("/style.css", func(c echo.Context) error {
		b, err := fs.ReadFile(files, "style.css")
		if err != nil {
			return err
		}
		return c.Blob(http.StatusOK, "text/css; charset=utf-8", b)
	})
	e.GET("/invoice-demo.pdf", func(c echo.Context) error {
		b, err := fs.ReadFile(files, "invoice-demo.pdf")
		if err != nil {
			return err
		}
		c.Response().Header().Set("Content-Disposition", `attachment; filename="invoice-demo-853933.pdf"`)
		return c.Blob(http.StatusOK, "application/pdf", b)
	})
	return e, nil
}
