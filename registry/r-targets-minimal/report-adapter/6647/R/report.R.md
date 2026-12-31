```r
render_summary <- function(template, output, summary) {
  if (!file.exists(template)) stop("Template is missing")
  if (file.exists(output)) stop("Refusing to overwrite a report")
  rmarkdown::render(input = template, output_file = output,
                    params = list(summary = summary), envir = new.env(parent = baseenv()))
}
```
