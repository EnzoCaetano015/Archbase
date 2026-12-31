```rust
mod commands;
mod state;
mod windows;
pub fn run() {
    tauri::Builder::default()
        .manage(state::DirtyState::default())
        .invoke_handler(tauri::generate_handler![commands::set_dirty, commands::confirm_close])
        .on_window_event(windows::on_window_event)
        .run(tauri::generate_context!())
        .expect("desktop runtime failed");
}
```
