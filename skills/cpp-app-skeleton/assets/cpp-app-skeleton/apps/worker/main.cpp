#include "myproject/engine.hpp"

#include <algorithm>
#include <chrono>
#include <csignal>
#include <iostream>
#include <string>
#include <string_view>
#include <thread>

namespace {
volatile std::sig_atomic_t stopping = 0;

void request_stop(int) {
    stopping = 1;
}

void run_task(myproject::Engine &engine, unsigned long long tick) {
    engine.set("last_tick", std::to_string(tick));
    std::cout << "tick " << engine.get("last_tick").value() << std::endl;
}
} // namespace

int main(int argc, char **argv) {
    using namespace std::chrono_literals;
    using Clock = std::chrono::steady_clock;
    const bool once = argc == 2 && std::string_view(argv[1]) == "--once";
    if (argc > 1 && !once) {
        std::cerr << "Usage: worker [--once]\n";
        return 2;
    }
    if (std::signal(SIGINT, request_stop) == SIG_ERR ||
        std::signal(SIGTERM, request_stop) == SIG_ERR) {
        std::cerr << "Failed to register shutdown handlers\n";
        return 1;
    }

    myproject::Engine engine;
    unsigned long long tick = 0;
    while (!stopping) {
        run_task(engine, ++tick);
        if (once) {
            break;
        }
        const auto next = Clock::now() + 1s;
        while (!stopping && Clock::now() < next) {
            std::this_thread::sleep_until(std::min(next, Clock::now() + 50ms));
        }
    }
}
