#include <algorithm>
#include <chrono>
#include <csignal>
#include <iostream>
#include <string_view>
#include <thread>

namespace {
volatile std::sig_atomic_t stopping = 0;

void request_stop(int) {
    stopping = 1;
}

void run_task(unsigned long long tick) {
    std::cout << "tick " << tick << std::endl;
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

    unsigned long long tick = 0;
    while (!stopping) {
        run_task(++tick);
        if (once) {
            break;
        }
        const auto next = Clock::now() + 1s;
        while (!stopping && Clock::now() < next) {
            std::this_thread::sleep_until(std::min(next, Clock::now() + 50ms));
        }
    }
}
