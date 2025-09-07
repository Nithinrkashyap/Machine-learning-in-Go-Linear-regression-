# Linear Regression in Go

A simple implementation of linear regression using Go's machine learning libraries, complete with visualization.

## Overview

This project demonstrates how to implement a basic linear regression model in Go using the `goml` (Go Machine Learning) library. It includes data visualization using the `gonum/plot` package to show both the training data points and the fitted regression line.

## Features

- Implements linear regression using gradient descent
- Visualizes the training data and regression line
- Makes predictions on new data points
- Saves the plot as a PNG image

## Prerequisites

- Go (1.16 or later)
- Go modules enabled

## Installation

1. Clone the repository:
   ```bash
   git clone [your-repository-url]
   cd Machine_learning_Go
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

## Usage

Run the program:
```bash
go run Linear_regression.go
```

This will:
1. Train a linear regression model on sample data
2. Generate a plot showing the data points and regression line
3. Save the plot as `linear_regression.png`
4. Print a prediction for x=6

## Dependencies

- `github.com/cdipaolo/goml/base` - Core machine learning functionality
- `github.com/cdipaolo/goml/linear` - Linear models implementation
- `gonum.org/v1/plot` - Plotting library

## Output

The program generates a plot showing:
- Blue points: Training data
- Red line: Fitted regression line

The plot is saved as `linear_regression.png` in the project directory.

## Example Prediction

The model is trained on the following data points:
- X: [1, 2, 3, 4, 5]
- Y: [2, 4, 6, 8, 10]

After training, it predicts the value of y when x=6.

## License

This project is open source and available under the [MIT License](LICENSE).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
