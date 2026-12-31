```rust
#[derive(Clone, serde::Serialize, serde::Deserialize, specta::Type)]
pub struct AppPreferences {
    pub theme: String,
}
impl Default for AppPreferences {
    fn default() -> Self {
        Self { theme: "system".into() }
    }
}
```
