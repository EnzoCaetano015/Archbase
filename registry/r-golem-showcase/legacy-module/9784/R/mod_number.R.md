```r
mod_number_ui <- function(id) {
  ns <- shiny::NS(id)
  shiny::tagList(shiny::actionButton(ns("generate"), "Generate"),
                 shiny::textOutput(ns("number")))
}
mod_number_server <- function(input, output, session, generator) {
  value <- shiny::eventReactive(input$generate, generator())
  output$number <- shiny::renderText(value())
}
```
