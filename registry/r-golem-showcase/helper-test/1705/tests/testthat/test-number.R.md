```r
testthat::test_that("number generation can be deterministic", {
  testthat::expect_equal(get_number(function(n) 0.5), 0.5)
  testthat::expect_error(get_number(function(n) NA_real_))
})
```
