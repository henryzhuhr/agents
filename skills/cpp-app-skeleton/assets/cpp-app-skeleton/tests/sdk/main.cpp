#include <myproject/engine.hpp>

int main() {
    myproject::Engine engine;
    engine.set("key", "value");
    auto result = engine.get("key");
    engine.close();
    return result == "value" && !engine.is_open() ? 0 : 1;
}
