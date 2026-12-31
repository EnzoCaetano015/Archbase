```r
summarise_values <- function(data) {
  stopifnot(is.data.frame(data), is.numeric(data$value))
  values <- data$value[is.finite(data$value)]
  if (!length(values)) stop("No finite observations")
  data.frame(n = length(values), mean = mean(values))
}
```
