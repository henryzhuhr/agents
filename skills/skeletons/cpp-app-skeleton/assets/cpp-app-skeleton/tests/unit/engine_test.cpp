#include "myproject/engine.hpp"

#include <stdexcept>

int main() {
    myproject::Engine first, second;
    if (!first.is_open() || first.get("key")) {
        return 1;
    }
    first.set("key", "one");
    auto snapshot = first.get("key");
    first.set("key", "two");
    if (first.get("key") != "two" || second.get("key")) {
        return 2;
    }
    first.close();
    first.close();
    if (first.is_open() || snapshot != "one") {
        return 3;
    }
    try {
        first.get("key");
        return 4;
    } catch (const std::logic_error &) {
    }
    try {
        first.set("key", "three");
        return 5;
    } catch (const std::logic_error &) {
    }
    second.set("key", "");
    return second.get("key") == "" ? 0 : 6;
}
