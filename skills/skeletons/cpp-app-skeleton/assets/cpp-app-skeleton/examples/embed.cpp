#include <myproject/engine.hpp>

#include <iostream>

int main() {
    myproject::Engine engine;
    engine.set("language", "C++20");
    if (auto value = engine.get("language")) {
        std::cout << *value << '\n';
        return 0;
    }
    return 1;
}
