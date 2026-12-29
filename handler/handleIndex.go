package handler

import (
	"log/slog"
	"net/http"

	"github.com/ShunsakuIsaji/dashboard_cuttle/internal/model"
)

func (app *App) HandleIndex() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		categories := []string{"milk_price", "wagyu_cow_a5", "wagyu_female", "compound_price"}

		latest := app.PriceRecords.GetLatest()

		chartData := app.PriceRecords.BuildChartData(categories)
		// replace dataset labels with human-readable labels
		chartData = model.ConvertChartDataLabels(chartData, app.ItemMetas)

		data := struct {
			Title                 string
			Latest_milk           model.PriceData
			Latest_wagyu_cow_a5   model.PriceData
			Latest_wagyu_female   model.PriceData
			Latest_compound_price model.PriceData
			ChartData             model.ChartData
		}{
			Title:                 "牛肉価格ダッシュボード",
			Latest_milk:           latest.GetDataByItems([]string{"milk_price"})[0],
			Latest_wagyu_cow_a5:   latest.GetDataByItems([]string{"wagyu_cow_a5"})[0],
			Latest_wagyu_female:   latest.GetDataByItems([]string{"wagyu_female"})[0],
			Latest_compound_price: latest.GetDataByItems([]string{"compound_price"})[0],
			ChartData:             chartData,
		}

		if err := app.Template.ExecuteTemplate(w, "index", data); err != nil {
			slog.Error("failed to execute template", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}
