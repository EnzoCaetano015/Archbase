```r
app_ui <- function(request) shiny::fluidPage(mod_analysis_ui("analysis"))
app_server <- function(input, output, session) {
  dataset <- shiny::reactiveVal(data.frame(value = numeric()))
  mod_analysis_server("analysis", dataset)
}
run_app <- function(...) shiny::shinyApp(ui = app_ui, server = app_server, ...)
```
