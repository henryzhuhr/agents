#include "myproject/storage.hpp"

int main() {
    myproject::Storage store;
    if (store.get("a")) {
        return 1;
    }
    store.set("a", "first");
    store.set("b", "second");
    store.set("a", "updated");
    return store.get("a") == "updated" && store.get("b") == "second" ? 0 : 1;
}
