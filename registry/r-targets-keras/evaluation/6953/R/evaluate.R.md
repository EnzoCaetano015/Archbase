```r
mean_squared_error <- function(actual, predicted) {
  stopifnot(is.numeric(actual), is.numeric(predicted))
  if (!length(actual) || length(actual) != length(predicted) ||
      any(!is.finite(actual)) || any(!is.finite(predicted))) {
    stop("Metric inputs must be finite and aligned")
  }
  mean((actual - predicted)^2)
}
```
