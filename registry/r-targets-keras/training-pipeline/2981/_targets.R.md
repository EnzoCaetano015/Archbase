```r
library(targets)
source("R/functions.R")
source("R/train.R")
list(
  tar_target(input_file, "data/training.csv", format = "file"),
  tar_target(data, prepare_data(utils::read.csv(input_file))),
  tar_target(units, c(8L, 16L)),
  tar_target(activation, c("relu", "tanh")),
  tar_target(model_file, train_model(data, units, activation),
             pattern = cross(units, activation), format = "file")
)
```
