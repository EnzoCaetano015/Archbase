```rust
use tauri::Manager;
use crate::state::DirtyState;
#[tauri::command]
pub fn set_dirty(state: tauri::State<'_, DirtyState>, dirty: bool) { state.set(dirty); }
#[tauri::command]
pub fn confirm_close(window: tauri::Window) -> Result<(), String> {
    let state = window.state::<DirtyState>();
    let was_dirty = state.get();
    state.set(false);
    if let Err(error) = window.close() {
        state.set(was_dirty);
        return Err(error.to_string());
    }
    Ok(())
}
```
