```rust
mod contracts;
use contracts::{GetParams, IpcResponse};
use crate::model::{Item, ModelManager};
#[tauri::command]
pub fn get_item(state: tauri::State<'_, ModelManager>, params: GetParams) -> IpcResponse<Item> {
    if params.id.trim().is_empty() {
        return Err("id is required".to_string()).into();
    }
    state.get(&params.id).into()
}
```
