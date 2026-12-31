```rust
use tauri_specta::{collect_commands, Builder};
pub fn builder() -> Builder<tauri::Wry> {
    Builder::<tauri::Wry>::new().commands(collect_commands![crate::commands::set_theme])
}
```
