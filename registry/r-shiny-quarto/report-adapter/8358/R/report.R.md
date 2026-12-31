```r
render_report <- function(input, output_file, params = list()) {
  if (!file.exists(input)) stop("Report template is missing")
  if (basename(output_file) != output_file) stop("Output must be a filename")
  destination <- file.path(dirname(input), output_file)
  if (file.exists(destination)) stop("Refusing to overwrite a report")
  quarto::quarto_render(input = input, output_file = output_file,
                       execute_params = params, quiet = TRUE)
  invisible(destination)
}
```
