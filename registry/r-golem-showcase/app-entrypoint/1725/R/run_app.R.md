```r
app_ui <- function(request) shiny::fluidPage(mod_number_ui("number"))
app_server <- function(input, output, session) {
  shiny::callModule(mod_number_server, "number", generator = get_number)
}
run_app <- function(...) {
  golem::with_golem_options(
    app = shiny::shinyApp(ui = app_ui, server = app_server),
    golem_opts = list(...)
  )
}
```
