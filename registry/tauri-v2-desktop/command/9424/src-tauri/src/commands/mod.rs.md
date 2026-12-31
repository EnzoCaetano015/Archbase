```rust
use std::sync::Mutex;
use crate::types::AppPreferences;

#[tauri::command]
#[specta::specta]
pub fn set_theme(
    theme: String,
    state: tauri::State<'_, Mutex<AppPreferences>>,
) -> Result<AppPreferences, String> {
    if !["light", "dark", "system"].contains(&theme.as_str()) {
        return Err("invalid theme".into());
    }
    let mut prefs = state.lock().map_err(|_| "preferences unavailable".to_string())?;
    prefs.theme = theme;
    Ok(prefs.clone())
}
```
