```r
app_ui <- function(request) shiny::fluidPage(mod_chart_ui("chart"))
app_server <- function(input, output, session) {
  values <- shiny::reactiveVal(numeric())
  mod_chart_server("chart", values)
}
run_app <- function(...) {
  golem::with_golem_options(shiny::shinyApp(app_ui, app_server), golem_opts = list(...))
}
```
