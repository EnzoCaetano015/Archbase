```r
accessible_card <- function(id, heading, ...) {
  stopifnot(is.character(id), length(id) == 1L, !is.na(id), nzchar(id))
  shiny::tags$section(
    "aria-labelledby" = id,
    shiny::tags$h2(id = id, tabindex = "-1", heading),
    shiny::tags$div(...)
  )
}
```
