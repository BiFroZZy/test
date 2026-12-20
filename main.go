package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/labstack/echo/v4"
)

//go:embed data/order.json web/*
var assets embed.FS

type Item struct {
	ID           int     `json:"id"`
	ClientName   string  `json:"clientName"`
	SupplierName *string `json:"supplierName"`
	SupplierSKU  *string `json:"supplierSku"`
	Quantity     int     `json:"quantity"`
	Unit         string  `json:"unit"`
	UnitPrice    *int64  `json:"unitPriceKopecks"`
	LineTotal    *int64  `json:"lineTotalKopecks"`
	ShippingETA  *string `json:"shippingEta"`
	Status       string  `json:"status"`
}

type Order struct {
	Number        string `json:"number"`
	PaymentStatus string `json:"paymentStatus"`
	Payer         struct {
		Name    string `json:"name"`
		INN     string `json:"inn"`
		KPP     string `json:"kpp"`
		Address string `json:"address"`
		Email   string `json:"email"`
	} `json:"payer"`
	Invoice struct {
		Number string `json:"number"`
	} `json:"invoice"`
	Items []Item `json:"items"`
}

type Step struct{ Title, Detail, State string }
type View struct {
	Order                           Order
	Stage                           int
	Title, Description, Next, Badge string
	Steps                           []Step
	Items                           []Item
	Count                           int
	Total                           int64
	Percent                         int
	InvoiceAvailable                bool
}

func money(n int64) string {
	rubles := strconv.FormatInt(n/100, 10)
	for i := len(rubles) - 3; i > 0; i -= 3 {
		rubles = rubles[:i] + " " + rubles[i:]
	}
	if n%100 != 0 {
		rubles += fmt.Sprintf(",%02d", n%100)
	}
	return rubles + " ₽"
}

func loadOrder() (Order, error) {
	var order Order
	b, err := assets.ReadFile("data/order.json")
	if err != nil {
		return order, err
	}
	err = json.Unmarshal(b, &order)
	return order, err
}

func makeView(order Order, stage int) View {
	v := View{Order: order, Stage: stage, InvoiceAvailable: stage > 0}
	steps := []Step{
		{Title: "Заявка получена", Detail: "Данные приняты"},
		{Title: "Подбор товаров", Detail: "Уточняем предложения"},
		{Title: "Предложение готово", Detail: "Можно изучить счёт"},
	}
	for i := range steps {
		switch {
		case i < stage:
			steps[i].State = "done"
		case i == stage:
			steps[i].State = "current"
		default:
			steps[i].State = "future"
		}
	}
	v.Steps = steps
	switch stage {
	case 0:
		v.Title, v.Description, v.Next, v.Badge = "Заявка получена", "Мы получили список товаров и передали его специалисту.", "Ожидайте начала подбора. От вас ничего не требуется.", "Получена"
	case 2:
		v.Title, v.Description, v.Next, v.Badge = "Предложение готово", "Предварительное предложение подготовлено по найденным товарам.", "Изучите счёт и уточните оставшуюся позицию у менеджера.", "Предложение готово"
	default:
		v.Title, v.Description, v.Next, v.Badge = "Подбираем товары", "Сверяем позиции заявки с предложениями поставщиков.", "От вас пока ничего не требуется. Мы продолжим подбор.", "В работе"
	}
	for _, item := range order.Items {
		if stage == 0 {
			item.SupplierName, item.SupplierSKU, item.UnitPrice, item.LineTotal, item.ShippingETA = nil, nil, nil, nil, nil
			item.Status = "pending"
		}
		v.Items = append(v.Items, item)
		if item.Status == "matched" && item.LineTotal != nil {
			v.Count++
			v.Total += *item.LineTotal
		}
	}
	if len(v.Items) > 0 {
		v.Percent = v.Count * 100 / len(v.Items)
	}
	return v
}

func pageTemplate() (*template.Template, error) {
	return template.New("index.html").Funcs(template.FuncMap{
		"money":   money,
		"number":  func(i int) string { return fmt.Sprintf("%02d", i) },
		"ordinal": func(i int) int { return i + 1 },
	}).ParseFS(assets, "web/index.html")
}

func main() {
	order, err := loadOrder()
	if err != nil {
		log.Fatal(err)
	}
	t, err := pageTemplate()
	if err != nil {
		log.Fatal(err)
	}
	e := echo.New()
	e.HideBanner = true
	e.GET("/", func(c echo.Context) error {
		stage := 1
		if n, err := strconv.Atoi(c.QueryParam("stage")); err == nil && n >= 0 && n <= 2 {
			stage = n
		}
		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return t.Execute(c.Response(), makeView(order, stage))
	})
	static, err := fs.Sub(assets, "web")
	if err != nil {
		log.Fatal(err)
	}
	e.GET("/style.css", echo.WrapHandler(http.FileServer(http.FS(static))))
	e.GET("/invoice-demo.pdf", func(c echo.Context) error {
		b, err := assets.ReadFile("web/invoice-demo.pdf")
		if err != nil {
			return err
		}
		c.Response().Header().Set("Content-Disposition", `attachment; filename="invoice-demo-853933.pdf"`)
		return c.Blob(http.StatusOK, "application/pdf", b)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
