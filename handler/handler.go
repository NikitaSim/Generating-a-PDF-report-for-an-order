package handler

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"

	"Report/repository"
	"Report/service"
)

func ShowHtmlHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Println("Conversions error")
		return
	}

	var orders repository.OrdersRepository
	order, ok := orders.GetOrderByID(idInt)
	if !ok {
		fmt.Println("Get order error")
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	t := service.HtmlRender()
	t.Execute(w, order)
}

func generatePDF(pdfPath, htmlPath string) error {
	cmd := exec.Command("wkhtmltopdf", htmlPath, pdfPath)
	return cmd.Run()
}

func OrderReportHandler(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		fmt.Println("Conversions error")
		return
	}

	var orders repository.OrdersRepository
	order, ok := orders.GetOrderByID(idInt)
	if !ok {
		fmt.Println("Get order error")
		return
	}

	htmlFile, err := os.Create("tempHtml.html")
	if err != nil {
		http.Error(w, "HTML file create error", http.StatusInternalServerError)
		return
	}
	defer os.Remove(htmlFile.Name())
	defer htmlFile.Close()

	t := service.HtmlRender()
	if err := t.Execute(htmlFile, order); err != nil {
		http.Error(w, "Template execute error", http.StatusInternalServerError)
		return
	}

	pdfFile, err := os.Create("pdfReport.pdf")
	if err != nil {
		http.Error(w, "PDF file create error", http.StatusInternalServerError)
		return
	}
	defer os.Remove(pdfFile.Name())
	defer pdfFile.Close()

	if err := generatePDF(pdfFile.Name(), htmlFile.Name()); err != nil {
		http.Error(w, "Generate PDF report error", http.StatusInternalServerError)
		return
	}

	pdfData, err := os.ReadFile(pdfFile.Name())
	if err != nil {
		http.Error(w, "Open PDF error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "inline; filename=pdfReport.pdf")
	w.WriteHeader(http.StatusOK)
	w.Write(pdfData)
}
