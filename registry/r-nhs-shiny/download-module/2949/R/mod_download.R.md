```r
mod_download_ui <- function(id) {
  ns <- shiny::NS(id)
  shiny::downloadLink(ns("data"), "Download chart data")
}
mod_download_server <- function(id, data) {
  shiny::moduleServer(id, function(input, output, session) {
    output$data <- shiny::downloadHandler(
      filename = function() "chart-data.csv",
      content = function(file) utils::write.csv(data(), file, row.names = FALSE)
    )
  })
}
```
