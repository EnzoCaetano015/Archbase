```r
get_number <- function(draw = stats::runif) {
  value <- draw(1L)
  if (!is.numeric(value) || length(value) != 1L || !is.finite(value)) {
    stop("Generator must return one finite number")
  }
  value
}
```
