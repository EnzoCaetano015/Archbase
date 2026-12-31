```r
mod_analysis_ui <- function(id) {
  ns <- shiny::NS(id)
  shiny::tagList(shiny::actionButton(ns("run"), "Analyse"), shiny::tableOutput(ns("summary")))
}
mod_analysis_server <- function(id, dataset) {
  shiny::moduleServer(id, function(input, output, session) {
    result <- shiny::eventReactive(input$run, {
      shiny::req(dataset())
      analyse(dataset())
    })
    output$summary <- shiny::renderTable(result())
    result
  })
}
```
