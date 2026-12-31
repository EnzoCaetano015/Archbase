```rust
#[derive(serde::Deserialize)]
pub struct GetParams { pub id: String }
#[derive(serde::Serialize)]
pub struct IpcResponse<T> { pub data: Option<T>, pub error: Option<String> }
impl<T> From<Result<T, String>> for IpcResponse<T> {
    fn from(value: Result<T, String>) -> Self {
        match value {
            Ok(data) => Self { data: Some(data), error: None },
            Err(error) => Self { data: None, error: Some(error) },
        }
    }
}
```
