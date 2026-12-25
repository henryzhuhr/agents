#include "myproject/engine.hpp"
#include "myproject/storage.hpp"

#include <stdexcept>
#include <utility>

namespace myproject {
struct Engine::Impl {
    Storage storage;
};

Engine::Engine() : impl_(std::make_unique<Impl>()) {}
Engine::~Engine() = default;

void Engine::close() noexcept {
    impl_.reset();
}

bool Engine::is_open() const noexcept {
    return impl_ != nullptr;
}

Engine::Impl &Engine::require_open() const {
    if (!impl_) {
        throw std::logic_error("engine is closed");
    }
    return *impl_;
}

void Engine::set(std::string key, std::string value) {
    require_open().storage.set(std::move(key), std::move(value));
}

std::optional<std::string> Engine::get(const std::string &key) const {
    return require_open().storage.get(key);
}
} // namespace myproject
