#include "myproject/engine.hpp"

#include <chrono>
#include <iostream>
#include <string>
#include <vector>

int main() {
    using Clock = std::chrono::steady_clock;
    constexpr int count = 10000;
    constexpr int rounds = 100;
    myproject::Engine engine;
    std::vector<std::string> keys;
    keys.reserve(count);
    for (int i = 0; i < count; ++i) {
        keys.push_back(std::to_string(i));
        engine.set(keys.back(), "value");
    }

    int hits = 0;
    const auto start = Clock::now();
    for (int round = 0; round < rounds; ++round) {
        for (const auto &key : keys) {
            hits += engine.get(key).has_value();
        }
    }
    const std::chrono::duration<double, std::nano> elapsed = Clock::now() - start;
    if (hits != count * rounds) {
        return 1;
    }
    std::cout << hits << " hits, " << elapsed.count() / hits << " ns/lookup\n";
}
