```r
prepare_data <- function(data) {
  stopifnot(is.data.frame(data), "target" %in% names(data))
  split <- rsample::initial_split(data, prop = 0.8)
  training <- rsample::training(split)
  recipe <- recipes::recipe(target ~ ., data = training)
  recipe <- recipes::step_dummy(recipe, recipes::all_nominal_predictors())
  recipe <- recipes::step_normalize(recipe, recipes::all_numeric_predictors())
  fitted <- recipes::prep(recipe, training = training)
  list(train = recipes::bake(fitted, new_data = training),
       test = recipes::bake(fitted, new_data = rsample::testing(split)))
}
```
