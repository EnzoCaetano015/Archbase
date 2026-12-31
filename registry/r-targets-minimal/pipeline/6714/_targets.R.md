```r
library(targets)
source("R/functions.R")
list(
  tar_target(input_file, "data/input.csv", format = "file"),
  tar_target(data, utils::read.csv(input_file)),
  tar_target(summary, summarise_values(data))
)
```
