```r
train_model <- function(data, units, activation) {
  x <- as.matrix(data$train[, setdiff(names(data$train), "target"), drop = FALSE])
  y <- data$train$target
  if (!is.numeric(x) || !is.numeric(y)) stop("Training data must be numeric")
  model <- keras::keras_model_sequential()
  model <- keras::layer_dense(model, units = units, activation = activation,
                               input_shape = ncol(x))
  model <- keras::layer_dense(model, units = 1L)
  keras::compile(model, optimizer = "adam", loss = "mean_squared_error")
  keras::fit(model, x = x, y = y, epochs = 1L, verbose = 0L)
  output <- tempfile(pattern = "trained-model-", fileext = ".h5")
  keras::save_model_hdf5(model, output)
  output
}
```
