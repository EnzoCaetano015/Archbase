```r
generate_pipeline <- function(config, output) {
  file <- config$data$file
  if (!is.character(file) || length(file) != 1L || is.na(file) || !nzchar(file)) {
    stop("config$data$file must be one path")
  }
  if (file.exists(output)) stop("Refusing to overwrite an existing pipeline")
  graph <- substitute({
    library(targets)
    list(tar_target(raw_file, FILE, format = "file"),
         tar_target(data, utils::read.csv(raw_file)))
  }, list(FILE = file))
  dput(graph, file = output)
  invisible(output)
}
```
