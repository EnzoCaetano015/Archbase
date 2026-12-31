```rust
use tauri::{Emitter, Manager};
use crate::state::DirtyState;
pub fn on_window_event(window: &tauri::Window, event: &tauri::WindowEvent) {
    if let tauri::WindowEvent::CloseRequested { api, .. } = event {
        if window.state::<DirtyState>().get() {
            api.prevent_close();
            if let Err(error) = window.emit("close-confirmation-required", ()) {
                eprintln!("Close confirmation event failed: {error}");
            }
        }
    }
}
```
