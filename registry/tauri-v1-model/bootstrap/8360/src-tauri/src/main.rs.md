```rust
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]
mod ipc;
mod model;
fn main() {
    tauri::Builder::default()
        .manage(model::ModelManager::default())
        .invoke_handler(tauri::generate_handler![ipc::get_item])
        .run(tauri::generate_context!())
        .expect("desktop runtime failed");
}
```
