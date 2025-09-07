package main

//y = mx+c
import (
	"fmt"
	"image/color"
	"log"

	"github.com/cdipaolo/goml/base"
	linear "github.com/cdipaolo/goml/linear"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func main() {

	X := [][]float64{{1}, {2}, {3}, {4}, {5}}
	Y := []float64{2, 4, 6, 8, 10}
	model := linear.NewLeastSquares(base.BatchGA,
		0.01,
		0.0,
		1000,
		X,
		Y)
	err := model.Learn()
	if err != nil {
		panic(err)
	}

	pts := make(plotter.XYs, len(X))
	for i := range X {
		pts[i].X = X[i][0]
		pts[i].Y = Y[i]
	}

	// Create line for predictions
	line := make(plotter.XYs, 100)
	for i := 0; i < 100; i++ {
		x := float64(i) / 10.0
		y, _ := model.Predict([]float64{x})
		line[i].X = x
		line[i].Y = y[0]
	}

	// Plot
	p := plot.New()
	p.Title.Text = "Linear Regression in Go"
	p.X.Label.Text = "X"
	p.Y.Label.Text = "Y"

	// Scatter (blue points)
	scatter, _ := plotter.NewScatter(pts)
	scatter.GlyphStyle.Color = color.RGBA{B: 255, A: 255}

	// Regression line (red)
	l, _ := plotter.NewLine(line)
	l.Color = color.RGBA{R: 255, A: 255}

	p.Add(scatter, l)

	// Save as PNG
	if err := p.Save(6*vg.Inch, 4*vg.Inch, "linear_regression.png"); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Plot saved to linear_regression.png")

	Predicted_output, err := model.Predict([]float64{6})
	if err != nil {
		panic(err)
	}
	fmt.Println("Prediction for x=6:", Predicted_output)

}
