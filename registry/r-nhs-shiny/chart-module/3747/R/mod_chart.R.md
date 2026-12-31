```r
mod_chart_ui <- function(id) {
  ns <- shiny::NS(id)
  accessible_card(ns("heading"), "Distribution",
    shiny::plotOutput(ns("chart")), mod_download_ui(ns("download")))
}
mod_chart_server <- function(id, values) {
  shiny::moduleServer(id, function(input, output, session) {
    output$chart <- shiny::renderPlot({
      data <- values()
      shiny::validate(shiny::need(length(data) > 0L, "No data"))
      graphics::hist(data, main = "Distribution", xlab = "Value")
    })
    mod_download_server("download", shiny::reactive(data.frame(value = values())))
  })
}
```
