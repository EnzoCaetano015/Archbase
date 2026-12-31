```rust
mod bindings;
mod commands;
mod types;
use std::sync::Mutex;

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    let bindings = bindings::builder();
    tauri::Builder::default()
        .manage(Mutex::new(types::AppPreferences::default()))
        .invoke_handler(bindings.invoke_handler())
        .run(tauri::generate_context!())
        .expect("desktop runtime failed");
}
```
